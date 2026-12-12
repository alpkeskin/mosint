package provider

import (
	"context"
	"slices"
	"testing"
)

func TestVerify(t *testing.T) {
	cases := map[string][]string{
		"a@gmail.com":           {"trait:free-provider"},
		"x@mailinator.com":      {"trait:disposable"},
		"Admin+ops@example.org": {"trait:role-account"},
		"info@yahoo.com":        {"trait:free-provider", "trait:role-account"},
		"jane@example.org":      nil,
	}
	for email, want := range cases {
		facts, err := Verify{}.Investigate(context.Background(), email)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range facts {
			got = append(got, f.To.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", email, got, want)
		}
	}
}
