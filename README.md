<div align="center" style="margin-bottom: 20px;">
  <img src="static/mosint-logo.png" alt="mosint" width="96px">
  <h1 align="center">
  mosint · Email OSINT, as an evidence graph
  </h1>
  <a href="https://trendshift.io/repositories/4785?utm_source=repository-badge&amp;utm_medium=badge&amp;utm_campaign=badge-repository-4785" target="_blank" rel="noopener noreferrer">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://trendshift.io/api/badge/repositories/4785?theme=dark"/>
      <img src="https://trendshift.io/api/badge/repositories/4785" alt="alpkeskin%2Fmosint | Trendshift" width="250" height="55"/>
    </picture>
  </a>
</div>

<p align="center">
  <a href="https://github.com/alpkeskin/mosint/releases"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/github/release/alpkeskin/mosint.svg?size=sm&mode=dark"><img alt="Release" src="https://shieldcn.dev/github/release/alpkeskin/mosint.svg?size=sm&mode=light"></picture></a>
  <a href="LICENSE"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/github/license/alpkeskin/mosint.svg?variant=ghost&size=sm&mode=dark"><img alt="License" src="https://shieldcn.dev/github/license/alpkeskin/mosint.svg?variant=ghost&size=sm&mode=light"></picture></a>
  <a href="https://github.com/alpkeskin/mosint/stargazers"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/github/stars/alpkeskin/mosint.svg?variant=secondary&size=sm&mode=dark"><img alt="GitHub stars" src="https://shieldcn.dev/github/stars/alpkeskin/mosint.svg?variant=secondary&size=sm&mode=light"></picture></a>
  <a href="https://github.com/alpkeskin/mosint/commits"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/github/last-commit/alpkeskin/mosint.svg?variant=secondary&size=sm&mode=dark"><img alt="Last commit" src="https://shieldcn.dev/github/last-commit/alpkeskin/mosint.svg?variant=secondary&size=sm&mode=light"></picture></a>
</p>
<p align="center">
  <a href="https://go.dev"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/badge/Go-1.26-00ADD8.svg?logo=go&variant=branded&size=sm&mode=dark"><img alt="Go 1.26" src="https://shieldcn.dev/badge/Go-1.26-00ADD8.svg?logo=go&variant=branded&size=sm&mode=light"></picture></a>
  <a href="#-api-and-mcp"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/badge/MCP-server-000000.svg?logo=modelcontextprotocol&variant=branded&size=sm&mode=dark"><img alt="MCP server" src="https://shieldcn.dev/badge/MCP-server-000000.svg?logo=modelcontextprotocol&variant=branded&size=sm&mode=light"></picture></a>
  <a href="#-quick-start"><picture><source media="(prefers-color-scheme: dark)" srcset="https://shieldcn.dev/badge/Container-Docker-2496ED.svg?logo=docker&variant=branded&size=sm&mode=dark"><img alt="Docker" src="https://shieldcn.dev/badge/Container-Docker-2496ED.svg?logo=docker&variant=branded&size=sm&mode=light"></picture></a>
</p>

<p align="center">
  <a href="#-quick-start">Quick start</a> ·
  <a href="#%EF%B8%8F-how-it-works">How it works</a> ·
  <a href="#-providers">Providers</a> ·
  <a href="#-api-and-mcp">API and MCP</a> ·
  <a href="#%EF%B8%8F-responsible-use">Responsible use</a>
</p>

<img src="static/screenshot-graph.png" alt="mosint graph export: the scanned address in the middle, providers' findings around it, solid edges for observed facts, dashed edges for possible leads, and the evidence panel open on a selected lead">

## 💎 Sponsors

<table>
  <tr>
    <td width="200">
      <a href="https://leakcheck.io/?from=gh_mosint" target="_blank" title="Data breach search engine">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="static/sponsors/leakcheck-logo-on-dark.svg">
          <img src="static/sponsors/leakcheck-logo-on-light.svg" width="180" alt="LeakCheck">
        </picture>
      </a>
    </td>
    <td>
    <a href="https://leakcheck.io/?from=gh_mosint" target="_blank">LeakCheck</a> is a data breach search engine with over 10 billion leaked records from 1,400+ sources. Look up an e-mail, username, phone number or domain in the browser or through the API. Built into mosint as the <code>leakcheck</code> provider. Use code MOSINT: 20% off your first payment.
    </td>
  </tr>
  <tr>
    <td width="200">
      <a href="https://netlas.io" target="_blank" title="Exposure Intelligence at Internet Scale">
        <picture>
          <source media="(prefers-color-scheme: dark)" srcset="static/sponsors/netlas-logo-on-dark.png">
          <img src="static/sponsors/netlas-logo-on-light.png" width="180" alt="Netlas">
        </picture>
      </a>
    </td>
    <td>
    <a href="https://netlas.io" target="_blank">Netlas</a> is a technical atlas of the internet, purpose-built for security professionals. The platform delivers up-to-date scan data across the entire IPv4 address space and billions of domain names, enriched with vulnerability data, geolocation, registration records, and specialized security indicators. Built into mosint as the <code>netlas</code> provider.
    </td>
  </tr>
  <tr>
    <td width="200">
      <a href="https://www.rapidproxy.io/?ref=alpkn" target="_blank" title="90M+ residential IPs across 195+ countries">
        <img src="static/sponsors/rapidproxy.svg" width="200" alt="RapidProxy">
      </a>
    </td>
    <td>
    <a href="https://www.rapidproxy.io/?ref=alpkn" target="_blank">RapidProxy</a> offers 90M+ residential IPs across 195+ countries, starting at $0.55/GB. Enjoy rotating & sticky sessions, HTTP(S)/SOCKS5, flexible geo-targeting, and non-expiring traffic. Use code RAPID10: 10% off.
    </td>
  </tr>
</table>

<i><sub>Do you want to show your ad here? Become a sponsor [here](https://github.com/sponsors/alpkeskin).</sub></i>

---

## 🎯 Overview

**mosint** takes one email address, asks a set of public sources what they
know, and builds a graph where every relationship carries its evidence: which
provider said it, where, and when. What a source states directly is
`observed`. Weaker signals, like the same username on another site, are kept
as `possible` leads and never presented as proof.

One Go binary. A CLI, a REST API and an MCP server for agents, plus a Maltego
transform. Most sources work without API keys.

---

## ✨ What it does

<table>
<tr>
<td width="50%" valign="top">

**🕸️ Evidence graph**
- Every edge cites its sources: provider, URL, time and a note
- `observed` facts and `possible` leads, never mixed up
- A second pass pivots on the usernames the first pass found
- Leads become facts only through verified links back to the email

</td>
<td width="50%" valign="top">

**🔌 Sixteen providers**
- Gravatar, DNS, PGP keys, GitHub, RDAP, IP and network
- Leaked-credential corpora and infostealer logs, without the secrets
- Public profiles on seven sites, by username
- Named breaches from LeakCheck, with dates and exposed data types
- Hosts, open ports and certificates behind the domain, from Netlas
- Optional keys for HIBP, Hunter, EmailRep, LeakCheck and Netlas

</td>
</tr>
<tr>
<td valign="top">

**📤 Outputs**
- Colored tree in the terminal, with the note behind every edge
- Interactive HTML graph in one file
- Markdown report, JSON, GraphML for Gephi, CSV
- Maltego local transform

</td>
<td valign="top">

**🕰️ Over time**
- Save snapshots and diff any two
- `monitor` rescans on a schedule and posts changes to a webhook
- New exposure details are reported, not only new edges
- A 24 hour answer cache keeps repeat scans inside free quotas

</td>
</tr>
<tr>
<td valign="top">

**🤖 For agents**
- MCP over streamable HTTP on the same port as REST
- `scan_email`, `get_scan` and `explain_edge` tools
- An agent can ask why an edge is only `possible`

</td>
<td valign="top">

**🛡️ Careful by default**
- `mosint providers` lists what each source receives
- Password values never enter the graph, output or logs
- Account checks are opt-in and never touch password resets
- Proxy support for HTTP and SOCKS

</td>
</tr>
</table>

---

## 🚀 Quick start

```bash
go install github.com/alpkeskin/mosint/v4/cmd/mosint@latest
mosint scan someone@example.com
```

Prebuilt binaries for Linux, macOS and Windows are on the
[releases page](https://github.com/alpkeskin/mosint/releases/latest).

Or use the Docker image (amd64 and arm64), for a scan or for the API and MCP server:

```bash
docker run --rm ghcr.io/alpkeskin/mosint scan someone@example.com
docker run --rm -e MOSINT_TOKEN=change-me -p 8080:8080 ghcr.io/alpkeskin/mosint
```

A scan prints the graph as a tree. Each line is one relationship, `(possible)`
marks a lead, the bracketed ids point to the evidence, and the dimmed line
under it is the evidence note:

<img src="static/screenshot-cli.png" alt="mosint scan output in a terminal: a tree of relationships from the email to a Gravatar profile, a GitHub account, the same username on four sites marked possible, and the domain's registrar, mail servers and hosting network">

Before your first real scan, two commands are worth knowing:

```bash
mosint providers    # what each provider sends, and where
mosint doctor       # which providers work right now, from this machine
```

### Outputs

`-o` picks the format from the file extension and can be repeated:

```bash
mosint scan -o graph.html -o report.md someone@example.com
mosint scan --json someone@example.com
```

| Extension  | What you get                                               |
|------------|------------------------------------------------------------|
| `.html`    | interactive graph in one file (loads Cytoscape from a CDN) |
| `.md`      | readable report: exposures, established facts, leads       |
| `.json`    | the full graph with all evidence                           |
| `.graphml` | for Gephi, yEd or Cytoscape desktop                        |
| `.csv`     | one row per relationship, for spreadsheets                 |

### Options for every scanning command

| Flag            | Effect                                                            |
|-----------------|-------------------------------------------------------------------|
| `--only a,b`    | run only these providers                                          |
| `--skip a,b`    | do not run these providers                                        |
| `--no-cache`    | always ask the providers; by default answers are reused for 24h   |
| `--proxy URL`   | send provider HTTP traffic through `http`, `https`, `socks5` or `socks5h` |
| `--enumerate`   | also run the opt-in account checks (see below)                    |

The cache lives in your user cache directory (`~/Library/Caches/mosint` on
macOS, `~/.cache/mosint` on Linux). File names are hashes, but the files hold
results, so the directory is private to your user. A provider's settings,
such as whether it has a key, are part of the cache key: adding a key takes
effect on the next scan. Answers older than 24 hours are deleted.

DNS lookups do not go through the proxy; they reveal only the domain.

---

## 🏗️ How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="static/architecture-dark.png">
  <img src="static/architecture.png" alt="Architecture: an email enters through the CLI, API, MCP or Maltego and reaches the scan engine; the engine asks public sources through a 24 hour cache and writes an evidence graph, which is rendered to exports and saved as snapshots that the monitor diffs on a schedule">
</picture>

The scan engine runs every provider in parallel with a 10 second budget each.
A provider that fails does not stop the scan: its error is recorded next to
the graph, and every other provider still answers.

### How a lead becomes a fact

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="static/leads-dark.png">
  <img src="static/leads.png" alt="Flowchart: pass one asks the providers; if it found usernames, pass two looks for the same username on seven sites and records each match as possible; a match is upgraded to observed only when the profile has a verified link back to something the email is tied to, otherwise it stays possible">
</picture>

`profiles` runs after the other providers, on the usernames they found. A
matching username on another site is only a lead. It is upgraded to
`observed` when that profile carries a verified link back to something the
email is already tied to: a Keybase cryptographic proof, or a GitHub account
connected through sign-in on dev.to. Links a person merely typed into their
own profile do not count.

<sub>Diagram sources live in <code>docs/diagrams/</code> (self-contained HTML and SVG, drawn with <a href="https://github.com/cathrynlavery/diagram-design">diagram-design</a>).</sub>

---

## 🔌 Providers

All providers in the default set work without keys. Keys raise limits or
enable more sources.

| Provider      | Sends                                  | To                                   | Key                  |
|---------------|----------------------------------------|--------------------------------------|----------------------|
| `gravatar`    | SHA-256 hash of the address            | api.gravatar.com                     |                      |
| `dns`         | domain only                            | your DNS resolver                    |                      |
| `pgp`         | full address                           | keys.openpgp.org (verified identities only) |               |
| `github`      | full address; usernames it finds       | api.github.com                       | `GITHUB_TOKEN` (optional) |
| `breach`      | full address                           | api.proxynova.com                    |                      |
| `infostealer` | full address                           | cavalier.hudsonrock.com              |                      |
| `verify`      | nothing (local lists)                  |                                      |                      |
| `ipapi`       | the domain's public IP                 | ipapi.co                             |                      |
| `rdap`        | registered domain only (skipped for free providers) | rdap.org, then the registry |                 |
| `profiles`    | usernames other providers found        | gitlab, keybase, docker hub, dev.to, hacker news, chess.com, lichess | |
| `hibp`        | full address                           | haveibeenpwned.com                   | `HIBP_API_KEY`       |
| `hunter`      | registered domain only (skipped for free providers) | api.hunter.io           | `HUNTER_API_KEY`     |
| `emailrep`    | full address                           | emailrep.io                          | `EMAILREP_API_KEY`   |
| `leakcheck` ([sponsor](https://leakcheck.io/?from=gh_mosint)) | full address | leakcheck.io   | `LEAKCHECK_API_KEY` (optional) |
| `netlas` ([sponsor](https://netlas.io)) | registered domain only (skipped for free providers) | app.netlas.io | `NETLAS_API_KEY` |
| `accounts`    | full address (only with `--enumerate`) | firefox, twitter, chess.com, lastpass, adobe | |

`mosint providers` prints this table from the code, so it is always current.
For an address on a subdomain, such as `cs.example.edu`, `rdap`, `hunter`
and `netlas` look up the registered domain (`example.edu`) and add a `PART_OF` edge.

### Leaked credentials

`breach` reads leaked passwords only to describe their shape (length and
character classes). The values never enter the graph, the output or any log.
`infostealer` reports only the fact of exposure, dates and service counts.

`leakcheck` lists the breaches an address appears in, with each breach's date
and the kinds of data it exposed. Without a key it uses
[LeakCheck](https://leakcheck.io/?from=gh_mosint)'s free public API. With your
own `LEAKCHECK_API_KEY` it uses the v2 API, which adds infostealer logs and
shows the exposed data per breach. In both cases mosint reads only breach
names, dates and field names. The leaked values themselves are never decoded.

### Hosts behind the domain

`netlas` asks [Netlas](https://netlas.io) which hosts its internet scans saw on
the email's domain, and adds their IP addresses, open ports and TLS certificates
to the graph. It needs your own `NETLAS_API_KEY` and reads the first 20 results,
so a large domain is a sample, not a full inventory. mosint never connects to
those hosts itself.

### Account checks (`--enumerate`)

Off by default. With `--enumerate`, mosint asks a few services' signup checks
whether the address is already registered. It never uses password-reset flows
(they would email the person) and never submits a password. It sends an honest
User-Agent; a service that blocks it is reported as an error, not worked around.

---

## 🕰️ History, diff and monitoring

```bash
mosint scan --save someone@example.com      # keep a snapshot
mosint history someone@example.com          # list snapshots
mosint diff someone@example.com             # compare the last two
mosint monitor --every 24h --webhook https://hooks.example.com/mosint you@yourcompany.com
```

Snapshots live in `~/.mosint/scans` (set `MOSINT_HOME` to move them).
`monitor` rescans without the cache, saves each scan, and prints and posts
what changed:

- A relationship missing from a newer scan is reported as "not seen this
  time", never as deleted: the source may have failed or changed its coverage.
- New details on an existing exposure, such as another infostealer log, are
  reported too.
- Relationships that involve an IP address are left out of the comparison,
  because CDNs and round-robin DNS return different addresses on every lookup.
- A source that starts failing is reported as a change, and every run says
  which sources are still failing, so a silent gap in coverage never reads as
  "no changes".
- When a source failed last time, its results are compared with the last scan
  where it worked. Its next good answer is not mistaken for a new finding.

Monitoring is meant for addresses and domains you own or are authorized to
assess.

---

## 🤖 API and MCP

```bash
MOSINT_TOKEN=change-me mosint serve --save
```

One port serves both. Without `MOSINT_TOKEN` the server listens on
127.0.0.1 only. Scans are rate limited (`--rate`, 30 a minute by default) to
protect provider quotas. `--save` keeps scans on disk across restarts.

**REST**

```
POST /v1/scan                 {"email": "..."}  → {"id": "...", "graph": {...}}
GET  /v1/scans/{id}
GET  /v1/scans/{id}/graph.html
GET  /healthz
```

**MCP** (streamable HTTP at `/mcp`)

| Tool           | What it does                                                         |
|----------------|----------------------------------------------------------------------|
| `scan_email`   | build the graph; returns a scan id with it                           |
| `get_scan`     | fetch a stored scan without querying providers again                 |
| `explain_edge` | status, what it means, and every piece of evidence behind one relationship |

### Maltego

`mosint maltego <email>` is a Maltego local transform. In Maltego, add a local
transform with the command set to the `mosint` binary, parameters `maltego`,
and input entity `maltego.EmailAddress`. Observed relationships come back with
weight 100, leads with weight 40; the relationship name is the link label.

---

## 🛡️ Responsible use

mosint reads public sources and is meant for authorized investigations:
security research, fraud and abuse analysis, and assessing your own or your
organization's exposure. Do not use it to stalk or harass people. Respect the
terms of the services it queries.

---

## 🧪 Development

```bash
go test ./...                              # unit tests, no network
go test -tags live ./internal/provider/    # live tests against the real services
```

Each provider has a canary input it is known to have data for. `mosint doctor`
and the live tests both use them, so a failing provider shows up the same way
in both.

## 📄 License

[MIT](LICENSE)
