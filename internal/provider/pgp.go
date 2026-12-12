package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	"github.com/alpkeskin/mosint/v4/internal/graph"
)

// PGP queries keys.openpgp.org, which only publishes identities their owners verified.
// Unverified keyservers (SKS/Ubuntu) are skipped on purpose: anyone can upload a key with any email.
type PGP struct{}

func (PGP) Name() string { return "pgp" }

func (PGP) Investigate(ctx context.Context, email string) ([]graph.Fact, error) {
	src := "https://keys.openpgp.org/vks/v1/by-email/" + url.PathEscape(email)
	code, body, err := request(ctx, http.MethodGet, src, nil, nil)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNotFound {
		return nil, nil
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("http %d", code)
	}
	fpr, uids, err := parseArmoredKey(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	seed := graph.NewEntity("email", email)
	key := graph.NewEntity("pgp_key", fpr)
	facts := []graph.Fact{{From: seed, To: key, Rel: "HAS_PGP_KEY", Source: src, Note: "email verified by keys.openpgp.org"}}
	for _, uid := range uids {
		a, err := mail.ParseAddress(uid)
		if err != nil {
			continue
		}
		if a.Address != "" && !strings.EqualFold(a.Address, email) {
			facts = append(facts, graph.Fact{From: key, To: graph.NewEntity("email", a.Address),
				Rel: "LISTS_EMAIL", Source: src, Note: "verified identity on the same key"})
		}
		if a.Name != "" {
			facts = append(facts, graph.Fact{From: key, To: graph.NewEntity("name", a.Name),
				Rel: "DISPLAYS_NAME", Status: graph.Possible, Source: src, Note: "self-reported in key user ID"})
		}
	}
	return facts, nil
}

// parseArmoredKey returns the first "Comment:" fingerprint and all User ID packets (tag 13).
func parseArmoredKey(r io.Reader) (fingerprint string, uids []string, err error) {
	var body strings.Builder
	inBlock, inHeaders := false, false
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "-----BEGIN PGP PUBLIC KEY BLOCK"):
			inBlock, inHeaders = true, true
		case strings.HasPrefix(line, "-----END"):
			inBlock = false
		case !inBlock:
		case inHeaders && line == "":
			inHeaders = false
		case inHeaders:
			if c, ok := strings.CutPrefix(line, "Comment: "); ok && fingerprint == "" && !strings.Contains(c, "<") {
				fingerprint = strings.ReplaceAll(c, " ", "")
			}
		case strings.HasPrefix(line, "="): // CRC24 checksum line
		default:
			body.WriteString(line)
		}
	}
	if err := sc.Err(); err != nil { // a cut-off body must not parse as a shorter key
		return "", nil, fmt.Errorf("armor: %w", err)
	}
	data, err := base64.StdEncoding.DecodeString(body.String())
	if err != nil {
		return "", nil, fmt.Errorf("armor: %w", err)
	}
	for len(data) > 0 {
		tag, n, hdr, err := packetHeader(data)
		if err != nil {
			return fingerprint, uids, err
		}
		if hdr+n > len(data) {
			return fingerprint, uids, errors.New("truncated packet")
		}
		if tag == 13 {
			uids = append(uids, string(data[hdr:hdr+n]))
		}
		data = data[hdr+n:]
	}
	if fingerprint == "" {
		fingerprint = "unknown"
	}
	return fingerprint, uids, nil
}

// packetHeader decodes an OpenPGP packet header (RFC 9580 §4.2) and returns tag, body length and header size.
func packetHeader(b []byte) (tag, n, hdr int, err error) {
	if b[0]&0x80 == 0 {
		return 0, 0, 0, errors.New("invalid packet header")
	}
	if b[0]&0x40 != 0 { // new format
		tag = int(b[0] & 0x3f)
		switch o := int(at(b, 1)); {
		case o < 192:
			return tag, o, 2, nil
		case o < 224:
			return tag, (o-192)<<8 + int(at(b, 2)) + 192, 3, nil
		case o == 255:
			return tag, int(at(b, 2))<<24 | int(at(b, 3))<<16 | int(at(b, 4))<<8 | int(at(b, 5)), 6, nil
		default:
			return 0, 0, 0, errors.New("partial body length not expected in key")
		}
	}
	tag = int(b[0]>>2) & 0x0f
	switch b[0] & 3 {
	case 0:
		return tag, int(at(b, 1)), 2, nil
	case 1:
		return tag, int(at(b, 1))<<8 | int(at(b, 2)), 3, nil
	case 2:
		return tag, int(at(b, 1))<<24 | int(at(b, 2))<<16 | int(at(b, 3))<<8 | int(at(b, 4)), 5, nil
	default:
		return 0, 0, 0, errors.New("indeterminate length not supported")
	}
}

// at reads a header byte; a short slice yields 0, which then fails the length check.
func at(b []byte, i int) byte {
	if i < len(b) {
		return b[i]
	}
	return 0
}
