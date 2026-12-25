package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/export"
	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
	"github.com/alpkeskin/mosint/v4/internal/scan"
	"github.com/alpkeskin/mosint/v4/internal/server"
	"github.com/alpkeskin/mosint/v4/internal/store"
)

var version = "dev" // set with -ldflags "-X main.version=..."

// go install builds without ldflags, but Go records the module version it fetched.
func init() {
	if bi, ok := debug.ReadBuildInfo(); ok && version == "dev" && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		version = bi.Main.Version
	}
	provider.UserAgent = "mosint/" + version
}

const usage = `mosint: email intelligence graph

Usage:
  mosint scan [options] [--json] [-o file]... [--save] <email>
                 investigate an email; -o writes .html .json .graphml .csv or .md (repeatable)
  mosint serve [options] [--addr :8080] [--rate 30] [--save]
                 REST API (/v1) + MCP (/mcp); --save keeps scans on disk across restarts
  mosint monitor [options] [--every 24h] [--webhook URL] [--once] <email>...
                 rescan on a schedule and report what changed (for addresses you own or may assess)
  mosint history <email>              list saved scans of an address
  mosint diff <email>                 compare its last two saved scans
  mosint diff <scan-id> <scan-id>     compare two saved scans
  mosint maltego <email>              Maltego local transform: prints entities as Maltego XML
  mosint providers                    what each provider sends, and where
  mosint doctor                       check which providers work right now
  mosint version

Options:
  --enumerate    also ask services' signup checks whether the address is registered
                 (opt-in: it contacts those services with the address)
  --only a,b     run only these providers (names from "mosint providers")
  --skip a,b     do not run these providers
  --no-cache     always query providers; by default answers are reused for 24h
  --proxy URL    send all provider HTTP traffic through a proxy
                 (http://, https://, socks5://, socks5h://; DNS lookups stay local)

Environment:
  MOSINT_TOKEN   bearer token for serve; without it serve binds to 127.0.0.1 only
  MOSINT_HOME    where saved scans live (default ~/.mosint)
  GITHUB_TOKEN   optional, raises the GitHub limits
  HTTPS_PROXY, HTTP_PROXY, NO_PROXY
                 standard proxy variables, used when --proxy is not given
  HIBP_API_KEY, HUNTER_API_KEY, EMAILREP_API_KEY, NETLAS_API_KEY
                 optional; each enables its provider
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmds := map[string]func([]string){
		"scan": runScan, "serve": runServe, "monitor": runMonitor, "history": runHistory,
		"diff": runDiff, "maltego": runMaltego, "providers": runProviders, "doctor": runDoctor,
		"version": func([]string) { fmt.Println(version) },
	}
	run, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	run(os.Args[2:])
}

// options are the provider-selection flags every scanning command shares.
type options struct {
	enumerate, noCache bool
	only, skip, proxy  string
}

func addOptions(fs *flag.FlagSet) *options {
	o := &options{}
	fs.BoolVar(&o.enumerate, "enumerate", false, "also run signup-check account enumeration")
	fs.BoolVar(&o.noCache, "no-cache", false, "always query providers")
	fs.StringVar(&o.only, "only", "", "comma-separated providers to run")
	fs.StringVar(&o.skip, "skip", "", "comma-separated providers to skip")
	fs.StringVar(&o.proxy, "proxy", "", "proxy URL for provider HTTP traffic")
	return o
}

// providers applies the flags. Call it after fs.Parse; it also sets the proxy.
func (o *options) providers() []provider.Provider {
	setProxy(o.proxy)
	ps := provider.Default()
	if o.enumerate {
		ps = append(ps, provider.Enumerate()...)
	}
	known := map[string]bool{}
	for _, p := range ps {
		known[p.Name()] = true
	}
	split := func(flagName, list string) map[string]bool {
		m := map[string]bool{}
		for _, n := range strings.Split(list, ",") {
			if n = strings.TrimSpace(n); n == "" {
				continue
			}
			if !known[n] { // a typo must not silently run (or skip) the wrong set
				log.Fatalf("--%s: unknown provider %q (see: mosint providers; accounts needs --enumerate)", flagName, n)
			}
			m[n] = true
		}
		return m
	}
	only, skip := split("only", o.only), split("skip", o.skip)
	ps = slices.DeleteFunc(ps, func(p provider.Provider) bool {
		return (len(only) > 0 && !only[p.Name()]) || skip[p.Name()]
	})
	if o.noCache {
		return ps
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ps
	}
	return provider.Cached(ps, filepath.Join(dir, "mosint"), 24*time.Hour)
}

func dataStore() *store.Store {
	home := os.Getenv("MOSINT_HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			log.Fatal(err)
		}
		home = filepath.Join(h, ".mosint")
	}
	return &store.Store{Dir: filepath.Join(home, "scans")}
}

// output is one file to write and the format to write it in.
type output struct {
	name string
	w    export.Writer
}

func writeFile(out output, g *graph.Graph) error {
	name, w := out.name, out.w
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := w(f, g); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func runScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	o := addOptions(fs)
	asJSON := fs.Bool("json", false, "print the graph as JSON")
	save := fs.Bool("save", false, "keep this scan for history, diff and monitor")
	var outs []output
	fs.Func("o", "write the graph to this file; format from extension (repeatable)", func(v string) error {
		w, ok := export.ByExt(v)
		if !ok {
			return fmt.Errorf("unknown format %q: use .html .json .graphml .csv or .md", v)
		}
		outs = append(outs, output{v, w})
		return nil
	})
	fs.Func("html", "write an interactive HTML graph to this file, whatever its name", func(v string) error {
		outs = append(outs, output{v, export.HTML})
		return nil
	})
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	g, err := scan.Run(context.Background(), fs.Arg(0), o.providers())
	if err != nil {
		log.Fatal(err)
	}
	for _, out := range outs {
		if err := writeFile(out, g); err != nil {
			log.Fatal(err)
		}
		fmt.Fprintf(os.Stderr, "written to %s\n", out.name)
	}
	if *save {
		id, err := dataStore().Save(g)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Fprintf(os.Stderr, "saved as %s\n", id)
	}
	if *asJSON {
		export.JSON(os.Stdout, g)
		return
	}
	printTree(os.Stdout, g, useColor(os.Stdout))
	printErrors(os.Stderr, g, useColor(os.Stderr))
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	o := addOptions(fs)
	addr := fs.String("addr", ":8080", "listen address")
	perMin := fs.Int("rate", 30, "max scans per minute")
	save := fs.Bool("save", false, "keep scans on disk (MOSINT_HOME) instead of memory")
	fs.Parse(args)

	token := os.Getenv("MOSINT_TOKEN")
	if token == "" {
		_, port, err := net.SplitHostPort(*addr)
		if err != nil {
			log.Fatal(err)
		}
		*addr = "127.0.0.1:" + port
		log.Printf("MOSINT_TOKEN not set: listening on %s only. Set a token to expose the server.", *addr)
	}
	s := &server.Server{Token: token, Providers: o.providers(), PerMinute: *perMin}
	if *save {
		s.Store = dataStore()
	}
	log.Printf("mosint %s serving REST on /v1 and MCP on /mcp at %s", version, *addr)
	// ReadHeaderTimeout stops slow clients holding connections open before auth runs;
	// IdleTimeout does the same between keep-alive requests (zero means forever).
	// No WriteTimeout: a scan can legitimately take 20s or more.
	srv := &http.Server{Addr: *addr, Handler: s.Handler(version),
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

// setProxy routes http.DefaultClient through raw by setting the variables
// net/http already honors. It must run before the first request: the
// environment is read once. A bad value exits rather than silently going direct.
func setProxy(raw string) {
	if raw == "" {
		return
	}
	const want = "want scheme://host:port with scheme http, https, socks5 or socks5h"
	u, err := url.Parse(raw)
	if err != nil { // the raw value may hold a password, so it is never printed
		log.Fatalf("invalid --proxy: %s", want)
	}
	if u.Host == "" || !slices.Contains([]string{"http", "https", "socks5", "socks5h"}, u.Scheme) {
		log.Fatalf("invalid --proxy %q: %s", u.Redacted(), want)
	}
	os.Setenv("HTTPS_PROXY", raw)
	os.Setenv("HTTP_PROXY", raw)
}

// ANSI styles, used only when the stream is a terminal.
const (
	dim    = "\033[2m"
	cyan   = "\033[36m"
	yellow = "\033[33m"
	red    = "\033[31m"
	reset  = "\033[0m"
)

// useColor follows the no-color.org convention and skips pipes, files and dumb terminals.
func useColor(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0 &&
		os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
}

// printTree walks edges from the seed so the terminal output reads like the graph.
// Each edge's evidence notes are printed under it, so the "why" is visible without --json.
func printTree(w io.Writer, g *graph.Graph, color bool) {
	paint := func(style, s string) string {
		if !color || s == "" {
			return s
		}
		return style + s + reset
	}
	values := map[string]string{}
	for _, e := range g.Entities {
		values[e.ID] = e.Value
	}
	notes := map[string]string{}
	for _, ev := range g.Evidence {
		notes[ev.ID] = ev.Note
	}
	out := map[string][]graph.Edge{}
	for _, e := range g.Edges {
		out[e.From] = append(out[e.From], e)
	}
	fmt.Fprintln(w, values[g.Seed])
	seen := map[string]bool{g.Seed: true}
	var walk func(id, indent string)
	walk = func(id, indent string) {
		for i, e := range out[id] {
			branch, next := "├── ", "│   "
			if i == len(out[id])-1 {
				branch, next = "└── ", "    "
			}
			mark := ""
			if e.Status != graph.Observed {
				mark = " " + paint(yellow, "("+e.Status+")")
			}
			fmt.Fprintf(w, "%s%s%s → %s%s  %s\n", indent, branch, paint(cyan, e.Type), values[e.To], mark,
				paint(dim, "["+strings.Join(e.Evidence, ",")+"]"))
			shown := map[string]bool{}
			for _, id := range e.Evidence {
				if n := notes[id]; n != "" && !shown[n] { // two providers often write the same note
					shown[n] = true
					fmt.Fprintf(w, "%s%s  %s\n", indent, next, paint(dim, n))
				}
			}
			if !seen[e.To] {
				seen[e.To] = true
				walk(e.To, indent+next)
			}
		}
	}
	walk(g.Seed, "")
}

// printErrors lists failed providers in a stable order.
func printErrors(w io.Writer, g *graph.Graph, color bool) {
	for _, p := range slices.Sorted(maps.Keys(g.Errors)) {
		line := "! " + p + ": " + g.Errors[p]
		if color {
			line = red + line + reset
		}
		fmt.Fprintln(w, line)
	}
}
