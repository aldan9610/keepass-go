package db

import (
	"encoding/base64"
	"time"
)

func parseTime(rfc3339 string) (time.Time, error) {
	if rfc3339 == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, rfc3339); err == nil {
		return t, nil
	}
	// tolerate "yyyy-mm-dd" date-only values from <input type="date">
	return time.Parse("2006-01-02", rfc3339[:min(10, len(rfc3339))])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func base64Std(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}
