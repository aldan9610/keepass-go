package db

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"net/url"
	"strconv"
	"strings"
	"time"

	g "github.com/tobischo/gokeepasslib/v3"
)

// TotpConfig holds the decoded TOTP settings of an entry.
type TotpConfig struct {
	Secret   string `json:"secret"`
	Issuer   string `json:"issuer"`
	Algorithm string `json:"algorithm"` // SHA1 | SHA256 | SHA512
	Digits   int    `json:"digits"`
	Period   int    `json:"period"`
	Encoder  string `json:"encoder"` // "" (standard) | "steam"
}

const steamAlphabet = "23456789BCDFGHJKMNPQRTVWXY"

// GetTOTPConfig extracts TOTP settings the KeePassXC way:
// 1) "otp" attribute (otpauth:// URI), 2) KeeOtp "key=..." string,
// 3) legacy TOTP Seed / TOTP Settings attributes,
// 4) KeePass2 native custom data TimeOtp-*.
func GetTOTPConfig(e *g.Entry) *TotpConfig {
	if uri := e.GetContent("otp"); uri != "" {
		if c := parseOtpAuthURI(uri); c != nil {
			return c
		}
	}
	if s := e.GetContent("KeeOtp"); s != "" {
		if c := parseKeeOtp(s); c != nil {
			return c
		}
	}
	if seed := e.GetContent("TOTP Seed"); seed != "" {
		c := &TotpConfig{Secret: seed, Algorithm: "SHA1", Digits: 6, Period: 30}
		if settings := e.GetContent("TOTP Settings"); settings != "" {
			parseLegacySettings(settings, c)
		}
		return c
	}
	if b32 := e.GetContent("TimeOtp-Secret-Base32"); b32 != "" {
		c := &TotpConfig{Secret: b32, Algorithm: "SHA1", Digits: 6, Period: 30}
		if a := e.GetContent("TimeOtp-Algorithm"); a != "" {
			c.Algorithm = normalizeAlg(a)
		}
		if d, err := strconv.Atoi(e.GetContent("TimeOtp-Length")); err == nil {
			c.Digits = d
		}
		if p, err := strconv.Atoi(e.GetContent("TimeOtp-Period")); err == nil && p > 0 {
			c.Period = p
		}
		return c
	}
	return nil
}

func parseOtpAuthURI(uri string) *TotpConfig {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "otpauth" {
		return nil
	}
	q := u.Query()
	c := &TotpConfig{
		Secret:   strings.ToUpper(strings.ReplaceAll(q.Get("secret"), " ", "")),
		Algorithm: "SHA1",
		Digits:   6,
		Period:   30,
	}
	if u.Host == "totp" {
		label := strings.TrimPrefix(u.Path, "/")
		if i := strings.Index(label, ":"); i >= 0 {
			c.Issuer = label[:i]
		} else {
			c.Issuer = label
		}
	}
	if iss := q.Get("issuer"); iss != "" {
		c.Issuer = iss
	}
	if a := q.Get("algorithm"); a != "" {
		c.Algorithm = normalizeAlg(a)
	}
	if d, err := strconv.Atoi(q.Get("digits")); err == nil && d > 0 {
		c.Digits = d
	}
	if p, err := strconv.Atoi(q.Get("period")); err == nil && p > 0 {
		c.Period = p
	}
	if enc := q.Get("encoder"); enc != "" {
		c.Encoder = enc
	}
	return c
}

func parseKeeOtp(s string) *TotpConfig {
	q, err := url.ParseQuery(s)
	if err != nil {
		return nil
	}
	c := &TotpConfig{
		Secret:   q.Get("key"),
		Algorithm: "SHA1",
		Digits:   6,
		Period:   30,
	}
	if d, err := strconv.Atoi(q.Get("size")); err == nil && d > 0 {
		c.Digits = d
	}
	if p, err := strconv.Atoi(q.Get("step")); err == nil && p > 0 {
		c.Period = p
	}
	if a := q.Get("otpHashMode"); a != "" {
		c.Algorithm = normalizeAlg(a)
	}
	return c
}

func parseLegacySettings(settings string, c *TotpConfig) {
	parts := strings.Split(settings, ";")
	if len(parts) < 2 {
		return
	}
	if p, err := strconv.Atoi(parts[0]); err == nil && p > 0 {
		c.Period = p
	}
	if parts[1] == "S" {
		c.Encoder = "steam"
		c.Digits = 5
	} else if d, err := strconv.Atoi(parts[1]); err == nil && d > 0 {
		c.Digits = d
	}
}

func normalizeAlg(a string) string {
	switch strings.ToUpper(strings.TrimSpace(a)) {
	case "SHA256", "HMAC-SHA-256":
		return "SHA256"
	case "SHA512", "HMAC-SHA-512":
		return "SHA512"
	default:
		return "SHA1"
	}
}

// TOTPNow computes the current TOTP value for the config.
func TOTPNow(c *TotpConfig) (string, int, error) {
	if c == nil || c.Secret == "" {
		return "", 0, fmt.Errorf("no TOTP secret")
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(
		strings.TrimRight(strings.ToUpper(c.Secret), "="))
	if err != nil {
		return "", 0, fmt.Errorf("invalid base32 secret: %w", err)
	}
	period := c.Period
	if period <= 0 {
		period = 30
	}
	now := time.Now()
	counter := uint64(now.Unix() / int64(period))

	var h func() hash.Hash
	switch c.Algorithm {
	case "SHA256":
		h = sha256.New
	case "SHA512":
		h = sha512.New
	default:
		h = sha1.New
	}
	mac := hmac.New(h, key)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac.Write(buf[:])
	sum := mac.Sum(nil)

	if c.Encoder == "steam" {
		// Steam: 5 chars, alphabet, reversed picking
		off := sum[len(sum)-1] & 0xf
		bin := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
		out := make([]byte, 0, 5)
		for i := 0; i < 5; i++ {
			out = append(out, steamAlphabet[bin%uint32(len(steamAlphabet))])
			bin /= uint32(len(steamAlphabet))
		}
		return string(out), int(period) - int(now.Unix()%int64(period)), nil
	}

	digits := c.Digits
	if digits <= 0 || digits > 10 {
		digits = 6
	}
	off := sum[len(sum)-1] & 0xf
	bin := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	code := fmt.Sprintf("%0*d", digits, bin%mod)
	return code, int(period) - int(now.Unix()%int64(period)), nil
}

// BuildOtpAuthURI renders an otpauth:// URI from a config (KeePassXC storage format).
func BuildOtpAuthURI(c *TotpConfig, username string) string {
	v := url.Values{}
	v.Set("secret", c.Secret)
	if c.Period != 30 {
		v.Set("period", strconv.Itoa(c.Period))
	}
	if c.Digits != 6 {
		v.Set("digits", strconv.Itoa(c.Digits))
	}
	if c.Issuer != "" {
		v.Set("issuer", c.Issuer)
	}
	if c.Algorithm != "SHA1" {
		v.Set("algorithm", c.Algorithm)
	}
	if c.Encoder == "steam" {
		v.Set("encoder", "steam")
	}
	issuer := c.Issuer
	if issuer == "" {
		issuer = "KeePassXC"
	}
	label := issuer
	if username != "" {
		label += ":" + username
	}
	return "otpauth://totp/" + label + "?" + v.Encode()
}

// SetTOTP writes TOTP settings into an entry using the KeePassXC "otp" attribute.
func (s *Session) SetTOTP(entryID string, c TotpConfig) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	setValue(e, "otp", BuildOtpAuthURI(&c, e.GetContent("UserName")), true)
	touchModified(e)
	s.markDirty()
	return nil
}

// RemoveTOTP deletes the otp attributes of an entry.
func (s *Session) RemoveTOTP(entryID string) error {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return err
	}
	removeValues(e, "otp", "TOTP Seed", "TOTP Settings", "KeeOtp",
		"TimeOtp-Secret-Base32", "TimeOtp-Algorithm", "TimeOtp-Length", "TimeOtp-Period")
	touchModified(e)
	s.markDirty()
	return nil
}

func removeValues(e *g.Entry, keys ...string) {
	var out []g.ValueData
	for _, v := range e.Values {
		drop := false
		for _, k := range keys {
			if v.Key == k {
				drop = true
				break
			}
		}
		if !drop {
			out = append(out, v)
		}
	}
	e.Values = out
}

// GetTOTP returns the current code and seconds-remaining for an entry.
func (s *Session) GetTOTP(entryID string) (string, int, error) {
	e, _, err := s.findEntry(entryID)
	if err != nil {
		return "", 0, err
	}
	c := GetTOTPConfig(e)
	if c == nil {
		return "", 0, fmt.Errorf("entry has no TOTP")
	}
	return TOTPNow(c)
}
