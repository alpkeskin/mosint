package provider

// Disclosure says what a provider sends where, so users can decide before scanning.
type Disclosure struct {
	Sends string `json:"sends"`
	To    string `json:"to"`
	Key   string `json:"key,omitempty"`
}

// Disclosures covers every provider in Default() and Enumerate(); a test enforces it.
var Disclosures = map[string]Disclosure{
	"gravatar":    {"SHA-256 hash of the address", "api.gravatar.com", ""},
	"dns":         {"domain only", "your DNS resolver", ""},
	"pgp":         {"full address", "keys.openpgp.org", ""},
	"github":      {"full address; usernames it finds", "api.github.com", "GITHUB_TOKEN (optional)"},
	"breach":      {"full address", "api.proxynova.com", ""},
	"infostealer": {"full address", "cavalier.hudsonrock.com", ""},
	"verify":      {"nothing (local lists)", "-", ""},
	"ipapi":       {"the domain's public IP", "ipapi.co", ""},
	"rdap":        {"registered domain only (skipped for free providers)", "rdap.org, then the domain's registry", ""},
	"profiles":    {"usernames found by other providers", "gitlab.com, keybase.io, hub.docker.com, dev.to, hacker-news.firebaseio.com, api.chess.com, lichess.org", ""},
	"hibp":        {"full address", "haveibeenpwned.com", "HIBP_API_KEY"},
	"hunter":      {"registered domain only (skipped for free providers)", "api.hunter.io", "HUNTER_API_KEY"},
	"emailrep":    {"full address", "emailrep.io", "EMAILREP_API_KEY"},
	"leakcheck":   {"full address", "leakcheck.io", "LEAKCHECK_API_KEY (optional)"},
	"netlas":      {"registered domain only (skipped for free providers)", "app.netlas.io", "NETLAS_API_KEY"},
	"accounts":    {"full address (only with --enumerate)", "firefox, twitter, chess.com, lastpass, adobe", ""},
}

// Sponsors links the providers whose companies sponsor mosint; "mosint providers" marks them.
var Sponsors = map[string]string{"leakcheck": leakcheckLink, "netlas": netlasLink}
