package db

import (
	"bufio"
	"crypto/rand"
	"embed"
	"math"
	"math/big"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

//go:embed assets/eff_large_wordlist.txt
var wordlistFS embed.FS

// GeneratorConfig mirrors KeePassXC's PasswordGeneratorWidget options.
type GeneratorConfig struct {
	Length           int    `json:"length"`
	Upper            bool   `json:"upper"`
	Lower            bool   `json:"lower"`
	Numbers          bool   `json:"numbers"`
	Braces           bool   `json:"braces"`     // ()[]{}
	Punctuation      bool   `json:"punctuation"` // , : ;
	Quotes           bool   `json:"quotes"`     // " '
	Dashes           bool   `json:"dashes"`     // - \ _ |
	Math             bool   `json:"math"`       // + * < > ~ ^ = %
	Logograms        bool   `json:"logograms"`  // # $ % & @ ` ! ? *
	ExtendedASCII    bool   `json:"extendedAscii"`
	ExcludeChars     string `json:"excludeChars"`
	ExtraChars       string `json:"extraChars"`
	ExcludeLookAlike bool   `json:"excludeLookAlike"`
	EveryGroup       bool   `json:"everyGroup"` // pick from every group
	Hex              bool   `json:"hex"`

	// passphrase mode
	Mode            string `json:"mode"` // "password" | "passphrase"
	WordCount       int    `json:"wordCount"`
	Separator       string `json:"separator"`
	WordCase        string `json:"wordCase"` // "lower" | "upper" | "title" | "mixed"
}

// DefaultGeneratorConfig returns KeePassXC defaults: length 32,
// upper+lower+numbers, special chars group, exclude look-alike off.
func DefaultGeneratorConfig() GeneratorConfig {
	return GeneratorConfig{
		Length: 32, Upper: true, Lower: true, Numbers: true,
		Braces: true, Punctuation: true, Quotes: true, Dashes: true, Math: true, Logograms: true,
		ExcludeLookAlike: false, EveryGroup: true,
		Mode: "password", WordCount: 7, Separator: " ", WordCase: "lower",
	}
}

const (
	upperSet   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lowerSet   = "abcdefghijklmnopqrstuvwxyz"
	numberSet  = "0123456789"
	braceSet   = "()[]{}"
	punctSet   = ",:;"
	quoteSet   = "\"'"
	dashSet    = "-\\_|"
	mathSet    = "+*<>~^=%"
	logogramSet = "#$&@`!?"
	lookAlike  = "0O1lI|B8G6"
	extendedSet = "€‚ƒ„…†‡ˆ‰Š‹ŒŽ''\"\"•–—˜™š›œžŸ¡¢£¤¥¦§¨©ª«¬®¯°±²³´µ¶·¸¹º»¼½¾¿"
)

// Generate returns a password/passphrase for the config.
func Generate(cfg GeneratorConfig) (string, error) {
	if cfg.Mode == "passphrase" {
		return generatePassphrase(cfg)
	}
	if cfg.Hex {
		cfg.Upper, cfg.Lower, cfg.Numbers = false, false, true
		cfg.Braces, cfg.Punctuation, cfg.Quotes, cfg.Dashes, cfg.Math, cfg.Logograms, cfg.ExtendedASCII = false, false, false, false, false, false, false
		cfg.ExcludeChars = appendHexExclusions(cfg.ExcludeChars)
	}
	var groups []string
	if cfg.Upper {
		groups = append(groups, upperSet)
	}
	if cfg.Lower {
		groups = append(groups, lowerSet)
	}
	if cfg.Numbers {
		groups = append(groups, numberSet)
	}
	if cfg.Braces {
		groups = append(groups, braceSet)
	}
	if cfg.Punctuation {
		groups = append(groups, punctSet)
	}
	if cfg.Quotes {
		groups = append(groups, quoteSet)
	}
	if cfg.Dashes {
		groups = append(groups, dashSet)
	}
	if cfg.Math {
		groups = append(groups, mathSet)
	}
	if cfg.Logograms {
		groups = append(groups, logogramSet)
	}
	if cfg.ExtendedASCII {
		groups = append(groups, extendedSet)
	}
	if cfg.ExtraChars != "" {
		groups = append(groups, cfg.ExtraChars)
	}
	if len(groups) == 0 {
		groups = []string{lowerSet + upperSet + numberSet}
	}
	length := cfg.Length
	if length <= 0 {
		length = 32
	}
	if cfg.EveryGroup && length < len(groups) {
		length = len(groups)
	}

	// build effective alphabet with exclusions
	applyExclusions(groups, cfg)

	var pw []byte
	if cfg.EveryGroup {
		for _, g := range groups {
			if g == "" {
				continue
			}
			c, err := randChar(g)
			if err != nil {
				return "", err
			}
			pw = append(pw, c)
		}
	}
	all := strings.Join(groups, "")
	for len(pw) < length {
		c, err := randChar(all)
		if err != nil {
			return "", err
		}
		pw = append(pw, c)
	}
	// Fisher-Yates shuffle
	for i := len(pw) - 1; i > 0; i-- {
		j, err := randInt(i + 1)
		if err != nil {
			return "", err
		}
		pw[i], pw[j] = pw[j], pw[i]
	}
	return string(pw), nil
}

func appendHexExclusions(exclude string) string {
	for _, c := range "abcdefgijklmnopqrstuvwxyzGHIJKLMNOPQRSTUVWXYZ" {
		if !strings.ContainsRune(exclude, c) {
			exclude += string(c)
		}
	}
	return exclude
}

func applyExclusions(groups []string, cfg GeneratorConfig) {
	excl := cfg.ExcludeChars
	if cfg.ExcludeLookAlike {
		excl += lookAlike
	}
	for i, g := range groups {
		var b strings.Builder
		for _, c := range g {
			if !strings.ContainsRune(excl, c) {
				b.WriteRune(c)
			}
		}
		groups[i] = b.String()
	}
}

func randChar(set string) (byte, error) {
	if set == "" {
		return 'a', nil
	}
	n, err := randInt(len(set))
	if err != nil {
		return 0, err
	}
	return set[n], nil
}

func randInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

var effWords []string

func loadEFF() ([]string, error) {
	if effWords != nil {
		return effWords, nil
	}
	f, err := wordlistFS.Open("assets/eff_large_wordlist.txt")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var words []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		w := strings.TrimSpace(sc.Text())
		if w != "" {
			words = append(words, w)
		}
	}
	effWords = words
	return words, nil
}

func generatePassphrase(cfg GeneratorConfig) (string, error) {
	words, err := loadEFF()
	if err != nil {
		return "", err
	}
	n := cfg.WordCount
	if n <= 0 {
		n = 7
	}
	sep := cfg.Separator
	if sep == "" {
		sep = " "
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		idx, err := randInt(len(words))
		if err != nil {
			return "", err
		}
		w := words[idx]
		switch cfg.WordCase {
		case "upper":
			w = strings.ToUpper(w)
		case "title":
			w = cases.Title(language.English).String(w)
		case "mixed":
			if i == 0 {
				w = strings.ToUpper(w)
			}
		}
		out = append(out, w)
	}
	return strings.Join(out, sep), nil
}

// Entropy estimates the entropy of a generated value (bits).
func Entropy(cfg GeneratorConfig) int {
	if cfg.Mode == "passphrase" {
		words, err := loadEFF()
		if err != nil {
			return 0
		}
		n := cfg.WordCount
		if n <= 0 {
			n = 7
		}
		return int(math.Round(math.Log2(float64(len(words))) * float64(n)))
	}
	var pool int
	if cfg.Hex {
		pool = 16
	} else {
		if cfg.Upper {
			pool += 26
		}
		if cfg.Lower {
			pool += 26
		}
		if cfg.Numbers {
			pool += 10
		}
		if cfg.Braces {
			pool += len(braceSet)
		}
		if cfg.Punctuation {
			pool += len(punctSet)
		}
		if cfg.Quotes {
			pool += len(quoteSet)
		}
		if cfg.Dashes {
			pool += len(dashSet)
		}
		if cfg.Math {
			pool += len(mathSet)
		}
		if cfg.Logograms {
			pool += len(logogramSet)
		}
		if cfg.ExtendedASCII {
			pool += len(extendedSet)
		}
		if cfg.ExtraChars != "" {
			pool += len([]rune(cfg.ExtraChars))
		}
	}
	if pool <= 1 {
		return 0
	}
	length := cfg.Length
	if length <= 0 {
		length = 32
	}
	return int(math.Round(math.Log2(float64(pool)) * float64(length)))
}

// StrengthLabel maps entropy to KeePassXC's quality labels.
func StrengthLabel(bits int) string {
	switch {
	case bits < 40:
		return "bad"
	case bits < 65:
		return "poor"
	case bits < 100:
		return "weak"
	case bits < 128:
		return "good"
	default:
		return "excellent"
	}
}
