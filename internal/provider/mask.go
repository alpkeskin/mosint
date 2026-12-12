package provider

import (
	"fmt"
	"strings"
)

// passwordPattern describes a leaked password without ever revealing it: length
// and which character classes it uses. The value is read to build this string
// and then discarded — it never enters a graph.Fact, the UI or the model.
func passwordPattern(pw string) string {
	if pw == "" {
		return "empty"
	}
	var lower, upper, digit, sym bool
	n := 0
	for _, r := range pw {
		n++
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		default:
			sym = true
		}
	}
	var cls []string
	for _, c := range []struct {
		on  bool
		lbl string
	}{{lower, "lower"}, {upper, "upper"}, {digit, "digit"}, {sym, "symbol"}} {
		if c.on {
			cls = append(cls, c.lbl)
		}
	}
	return fmt.Sprintf("%d chars · %s", n, strings.Join(cls, "+"))
}
