package scan

import "testing"

func TestNormalize(t *testing.T) {
	ok := map[string]string{
		"a@b.com":      "a@b.com",
		" John@B.COM ": "John@b.com",
	}
	for in, want := range ok {
		got, err := Normalize(in)
		if err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "nope", "Bob <a@b.com>", "a@b.com, c@d.com"} {
		if _, err := Normalize(bad); err == nil {
			t.Errorf("Normalize(%q) should fail", bad)
		}
	}
}
