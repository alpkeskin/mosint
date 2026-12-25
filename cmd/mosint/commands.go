package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/alpkeskin/mosint/v4/internal/export"
	"github.com/alpkeskin/mosint/v4/internal/graph"
	"github.com/alpkeskin/mosint/v4/internal/provider"
	"github.com/alpkeskin/mosint/v4/internal/scan"
	"github.com/alpkeskin/mosint/v4/internal/store"
)

func runProviders([]string) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROVIDER\tSENDS\tTO\tKEY\tSPONSOR")
	for _, p := range append(provider.Default(), provider.Enumerate()...) {
		d := provider.Disclosures[p.Name()]
		key := d.Key
		if key == "" {
			key = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", p.Name(), d.Sends, d.To, key, provider.Sponsors[p.Name()])
	}
	tw.Flush()
}

func runDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	proxy := fs.String("proxy", "", "proxy URL for provider HTTP traffic")
	fs.Parse(args)
	setProxy(*proxy)
	ps := append(provider.Default(), provider.Enumerate()...)
	results := make([]provider.Health, len(ps))
	var wg sync.WaitGroup
	for i, p := range ps {
		wg.Go(func() { results[i] = provider.Check(context.Background(), p) })
	}
	wg.Wait()

	color := useColor(os.Stdout)
	style := map[string]string{provider.OK: cyan, provider.Off: dim, provider.Limited: yellow, provider.Failed: red}
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PROVIDER\tSTATUS\tTIME\tDETAIL")
	failed := false
	for _, h := range results {
		took := "-"
		if h.Took > 0 {
			took = h.Took.Round(10 * time.Millisecond).String()
		}
		status := h.Status
		if color { // padded before styling so tabwriter still aligns the columns
			status = style[h.Status] + fmt.Sprintf("%-7s", h.Status) + reset
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", h.Provider, status, took, h.Detail)
		failed = failed || h.Status == provider.Failed
	}
	tw.Flush()
	if failed {
		os.Exit(1)
	}
}

func runHistory(args []string) {
	if len(args) != 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	seed := seedID(args[0])
	st := dataStore()
	ids, err := st.History(seed)
	if err != nil {
		log.Fatal(err)
	}
	if len(ids) == 0 {
		fmt.Println("no saved scans; run: mosint scan --save " + args[0])
		return
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "SCAN\tWHEN\tEDGES\tFAILED PROVIDERS")
	for _, id := range ids {
		g, err := st.Load(id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%d\n", id, g.ScannedAt.Local().Format("2006-01-02 15:04"), len(g.Edges), len(g.Errors))
	}
	tw.Flush()
}

func seedID(email string) string {
	e, err := scan.Normalize(email)
	if err != nil {
		log.Fatal(err)
	}
	return graph.NewEntity("email", e).ID
}

func runDiff(args []string) {
	st := dataStore()
	var a, b string
	var old, cur *graph.Graph
	var err error
	switch len(args) {
	case 1: // same comparison monitor makes, so the two never disagree
		ids, err := st.History(seedID(args[0]))
		if err != nil {
			log.Fatal(err)
		}
		if len(ids) < 2 {
			log.Fatalf("need two saved scans of %s, have %d; run: mosint scan --save %s", args[0], len(ids), args[0])
		}
		a, b = ids[len(ids)-2], ids[len(ids)-1]
		if old, err = baseline(st, ids[:len(ids)-1]); err != nil {
			log.Fatalf("%s: %v", a, err)
		}
	case 2: // two scans the user picked: compared as they are
		a, b = args[0], args[1]
		if old, err = st.Load(a); err != nil {
			log.Fatalf("%s: %v", a, err)
		}
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if cur, err = st.Load(b); err != nil {
		log.Fatalf("%s: %v", b, err)
	}
	fmt.Printf("%s → %s\n", a, b)
	printDiff(os.Stdout, graph.Compare(old, cur), useColor(os.Stdout))
}

// printDiff shows changes; "not seen" is worded so it never claims something was deleted.
func printDiff(w io.Writer, d graph.Diff, color bool) {
	paint := func(style, s string) string {
		if !color {
			return s
		}
		return style + s + reset
	}
	edge := func(e graph.Edge) string { return e.From + "  " + e.Type + " →  " + e.To }
	if d.Empty() {
		fmt.Fprintln(w, "no changes")
	}
	for _, e := range d.Added {
		fmt.Fprintln(w, paint(cyan, "+ "+edge(e)))
	}
	for _, c := range d.StatusChanged {
		fmt.Fprintln(w, paint(yellow, "~ "+edge(c.Edge)+"  ("+c.Was+" → "+c.Edge.Status+")"))
	}
	for _, c := range d.Exposure {
		fmt.Fprintln(w, paint(red, "! "+edge(c.Edge)+"  exposure changed"))
		fmt.Fprintln(w, paint(dim, "    was: "+c.Was))
		fmt.Fprintln(w, paint(dim, "    now: "+c.Now))
	}
	for _, e := range d.NotSeen {
		fmt.Fprintln(w, paint(dim, "? "+edge(e)+"  (not seen this time; the source may have failed or changed coverage)"))
	}
	for _, p := range slices.Sorted(maps.Keys(d.NewErrors)) {
		fmt.Fprintln(w, paint(red, "! "+p+": "+d.NewErrors[p]))
	}
}

// baseline is the newest snapshot in ids (oldest first), with what each provider
// that failed in it found the last time it worked. Monitor and diff both compare
// against it, so a provider's recovery is never reported as a new finding.
func baseline(st *store.Store, ids []string) (*graph.Graph, error) {
	prev, err := st.Load(ids[len(ids)-1])
	if err != nil {
		return nil, err
	}
	var earlier []*graph.Graph // newest first
	for i := len(ids) - 2; len(prev.Errors) > 0 && i >= 0 && len(earlier) < maxBackfill; i-- {
		if h, err := st.Load(ids[i]); err == nil {
			earlier = append(earlier, h)
		}
	}
	return graph.Backfill(prev, earlier), nil
}

const maxBackfill = 30 // bounds the snapshots read when a provider keeps failing

const minMonitorInterval = time.Hour // polite to free providers; most data changes daily at most

func runMonitor(args []string) {
	fs := flag.NewFlagSet("monitor", flag.ExitOnError)
	o := addOptions(fs)
	every := fs.Duration("every", 24*time.Hour, "time between scans (minimum 1h)")
	webhook := fs.String("webhook", "", "POST changes as JSON to this URL")
	once := fs.Bool("once", false, "scan once, report changes since the last saved scan, and exit")
	fs.Parse(args)
	if fs.NArg() == 0 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if *every < minMonitorInterval {
		log.Fatalf("--every must be at least %s", minMonitorInterval)
	}
	for _, e := range fs.Args() { // fail before the first scan, not hours later
		if _, err := scan.Normalize(e); err != nil {
			log.Fatalf("%s: %v", e, err)
		}
	}
	o.noCache = true // a cached answer would hide the very changes monitor looks for
	ps, st := o.providers(), dataStore()
	for {
		for _, e := range fs.Args() {
			if err := monitorOnce(context.Background(), e, ps, st, *webhook, os.Stdout); err != nil {
				log.Printf("%s: %v", e, err)
			}
		}
		if *once {
			return
		}
		time.Sleep(*every)
	}
}

// monitorOnce scans, saves, and reports changes against the previous saved scan.
func monitorOnce(ctx context.Context, email string, ps []provider.Provider, st *store.Store, webhook string, out io.Writer) error {
	g, err := scan.Run(ctx, email, ps)
	if err != nil {
		return err
	}
	prevIDs, err := st.History(g.Seed)
	if err != nil {
		return err
	}
	id, err := st.Save(g)
	if err != nil {
		return err
	}
	if len(prevIDs) == 0 {
		fmt.Fprintf(out, "%s: baseline saved as %s\n", email, id)
		printErrors(out, g, false)
		return nil
	}
	prevID := prevIDs[len(prevIDs)-1]
	base, err := baseline(st, prevIDs)
	if err != nil {
		return err
	}
	d := graph.Compare(base, g)
	if d.Empty() {
		fmt.Fprintf(out, "%s: no changes since %s\n", email, prevID)
	} else {
		fmt.Fprintf(out, "%s: changes since %s\n", email, prevID)
		printDiff(out, d, false)
	}
	for _, p := range slices.Sorted(maps.Keys(g.Errors)) { // new failures are in the diff; say which persist
		switch _, isNew := d.NewErrors[p]; {
		case isNew:
		case g.Answered(p):
			fmt.Fprintf(out, "! %s: %s (partial: its other checks answered)\n", p, g.Errors[p])
		default:
			fmt.Fprintf(out, "! %s: %s (still failing; this source is not being checked)\n", p, g.Errors[p])
		}
	}
	if d.Empty() || webhook == "" {
		return nil
	}
	body, err := json.Marshal(map[string]any{"email": email, "scan_id": id, "previous_id": prevID, "diff": d})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("webhook: http %d", resp.StatusCode)
	}
	return nil
}

// runMaltego is a Maltego local transform: Maltego runs "mosint maltego <value> [properties]".
func runMaltego(args []string) {
	fs := flag.NewFlagSet("maltego", flag.ExitOnError)
	o := addOptions(fs)
	fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	// Maltego passes entity properties as a separate argument; '#' is legal in a local part, so the value is used as is.
	g, err := scan.Run(context.Background(), fs.Arg(0), o.providers())
	if err != nil {
		log.Fatal(err)
	}
	if err := export.Maltego(os.Stdout, g); err != nil {
		log.Fatal(err)
	}
}
