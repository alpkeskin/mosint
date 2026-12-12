package provider

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestParseArmoredKey(t *testing.T) {
	uid1, uid2 := "Test User <test@example.com>", "other@example.org"
	var pkts []byte
	pkts = append(pkts, 0xC6, 3, 1, 2, 3)      // new-format tag 6 (public key), ignored
	pkts = append(pkts, 0xCD, byte(len(uid1))) // new-format tag 13 (user id)
	pkts = append(pkts, uid1...)
	pkts = append(pkts, 0xB4, byte(len(uid2))) // old-format tag 13
	pkts = append(pkts, uid2...)
	armored := "-----BEGIN PGP PUBLIC KEY BLOCK-----\nComment: ABCD 1234\nComment: <test@example.com>\n\n" +
		base64.StdEncoding.EncodeToString(pkts) + "\n=AAAA\n-----END PGP PUBLIC KEY BLOCK-----\n"

	fpr, uids, err := parseArmoredKey(strings.NewReader(armored))
	if err != nil {
		t.Fatal(err)
	}
	if fpr != "ABCD1234" {
		t.Errorf("fingerprint = %q", fpr)
	}
	if len(uids) != 2 || uids[0] != uid1 || uids[1] != uid2 {
		t.Errorf("uids = %q", uids)
	}

	// truncated packet must error, not panic
	bad := "-----BEGIN PGP PUBLIC KEY BLOCK-----\n\n" + base64.StdEncoding.EncodeToString([]byte{0xCD, 50, 'x'}) + "\n-----END PGP PUBLIC KEY BLOCK-----\n"
	if _, _, err := parseArmoredKey(strings.NewReader(bad)); err == nil {
		t.Error("want error on truncated packet")
	}
}
