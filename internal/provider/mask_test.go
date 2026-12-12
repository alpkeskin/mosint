package provider

import (
	"strings"
	"testing"
)

func TestPasswordPattern(t *testing.T) {
	cases := map[string]string{
		"hunter2":  "7 chars · lower+digit",
		"P@ssw0rd": "8 chars · lower+upper+digit+symbol",
		"ABCDEF":   "6 chars · upper",
		"123456":   "6 chars · digit",
		"":         "empty",
	}
	for pw, want := range cases {
		if got := passwordPattern(pw); got != want {
			t.Errorf("passwordPattern(%q) = %q, want %q", pw, got, want)
		}
	}
}

// The pattern must never leak the password itself.
func TestPasswordPatternHidesValue(t *testing.T) {
	for _, pw := range []string{"hunter2", "S3cr3t!Pass", "correcthorse"} {
		if strings.Contains(passwordPattern(pw), pw) {
			t.Errorf("pattern for %q contains the value", pw)
		}
	}
}
