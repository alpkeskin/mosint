#!/usr/bin/env python3
"""Generate mosint's README diagrams (diagram-design grammar, mosint brand tokens).
Writes light + dark HTML into docs/diagrams/. render.sh turns them into PNGs."""
import pathlib

OUT = pathlib.Path(__file__).resolve().parent

# Accent is the logo's lime. On white it fails contrast, so light mode uses a deep olive.
TOKENS = {
    "light": dict(paper="#ffffff", ink="#111111", muted="#5c5c5c", soft="#8a8a8a",
                  rule="rgba(17,17,17,0.12)", accent="#556100", accent_tint="rgba(214,227,111,0.28)",
                  accent_soft="rgba(85,97,0,0.50)", link="#2a78d6", store_fill="rgba(17,17,17,0.05)",
                  ext_fill="rgba(17,17,17,0.03)", ext_stroke="rgba(17,17,17,0.30)", ext_tag="rgba(17,17,17,0.22)",
                  input_fill="rgba(92,92,92,0.10)", input_stroke="#8a8a8a", backend_fill="#ffffff",
                  tag_stroke="rgba(17,17,17,0.40)", num="rgba(17,17,17,0.06)"),
    "dark": dict(paper="#0d1117", ink="#f0f0f0", muted="#b3b3b3", soft="#8b8b8b",
                 rule="rgba(240,240,240,0.12)", accent="#d6e36f", accent_tint="rgba(214,227,111,0.10)",
                 accent_soft="rgba(214,227,111,0.50)", link="#3987e5", store_fill="rgba(240,240,240,0.05)",
                 ext_fill="rgba(240,240,240,0.03)", ext_stroke="rgba(240,240,240,0.30)", ext_tag="rgba(240,240,240,0.22)",
                 input_fill="rgba(179,179,179,0.10)", input_stroke="#8b8b8b", backend_fill="#1c2129",
                 tag_stroke="rgba(240,240,240,0.40)", num="rgba(240,240,240,0.06)"),
}

SANS = "'Geist', sans-serif"
MONO = "'Geist Mono', monospace"
WIDTH = 1080  # default page width in CSS px; render.sh screenshots each page at its own size, 2x


def page(title, eyebrow, h1, svg, t, height, width=WIDTH):
    return f"""<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width={width}">
  <meta name="render-size" content="{width}x{height}">
  <title>{title}</title>
  <link href="https://fonts.googleapis.com/css2?family=Instrument+Serif&family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500;600&display=swap" rel="stylesheet">
  <style>
    *, *::before, *::after {{ box-sizing: border-box; margin: 0; padding: 0; }}
    body {{ font-family: 'Geist', system-ui, sans-serif; background: {t['paper']}; color: {t['ink']};
      width: {width}px; padding: 40px; }}
    .eyebrow {{ font-family: 'Geist Mono', ui-monospace, monospace; font-size: 0.66rem; font-weight: 500; letter-spacing: 0.18em;
      text-transform: uppercase; color: {t['muted']}; margin-bottom: 0.5rem; }}
    h1 {{ font-family: 'Instrument Serif', serif; font-size: 2rem; font-weight: 400; letter-spacing: -0.02em;
      line-height: 1.15; margin-bottom: 1.5rem; }}
    svg {{ width: 100%; display: block; }}
  </style>
</head>
<body>
  <p class="eyebrow">{eyebrow}</p>
  <h1>{h1}</h1>
{svg}
</body>
</html>
"""


def defs(t):
    return f"""        <defs>
          <marker id="arrow" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="{t['muted']}"/></marker>
          <marker id="arrow-accent" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="{t['accent']}"/></marker>
          <marker id="arrow-link" markerWidth="8" markerHeight="6" refX="7" refY="3" orient="auto"><polygon points="0 0, 8 3, 0 6" fill="{t['link']}"/></marker>
        </defs>
        <rect width="100%" height="100%" fill="{t['paper']}"/>
"""


def label(t, cx, y, text, color=None, ls="0.08em"):
    color = color or t["muted"]
    w = 8 + 6 * len(text)
    return (f'        <rect x="{cx - w/2:g}" y="{y}" width="{w}" height="12" rx="2" fill="{t["paper"]}"/>\n'
            f'        <text x="{cx:g}" y="{y + 9}" fill="{color}" font-size="8" font-family="{MONO}" text-anchor="middle" letter-spacing="{ls}">{text}</text>\n')


def line(t, d, kind="muted", dash=False):
    color, marker, width = {"muted": (t["muted"], "arrow", 1.2), "accent": (t["accent"], "arrow-accent", 1.4),
                            "link": (t["link"], "arrow-link", 1.2)}[kind]
    extra = ' stroke-dasharray="4,3"' if dash else ""
    return f'        <path d="{d}" fill="none" stroke="{color}" stroke-width="{width}"{extra} marker-end="url(#{marker})"/>\n'


def node(t, x, y, w, h, kind, tag, name, sub):
    fills = {
        "focal": (t["accent_tint"], t["accent"], t["accent_soft"], t["accent"]),
        "backend": (t["backend_fill"], t["ink"], t["tag_stroke"], t["ink"]),
        "store": (t["store_fill"], t["muted"], t["tag_stroke"], t["muted"]),
        "ext": (t["ext_fill"], t["ext_stroke"], t["ext_tag"], t["soft"]),
        "input": (t["input_fill"], t["input_stroke"], t["ext_tag"], t["soft"]),
    }
    fill, stroke, tag_stroke, tag_ink = fills[kind]
    cx, cy = x + w / 2, y + h / 2
    tw = 8 + 6 * len(tag)
    return (f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" fill="{t["paper"]}"/>\n'
            f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" fill="{fill}" stroke="{stroke}" stroke-width="1"/>\n'
            f'        <rect x="{x+8}" y="{y+8}" width="{tw}" height="12" rx="2" fill="transparent" stroke="{tag_stroke}" stroke-width="0.8"/>\n'
            f'        <text x="{x+8+tw/2:g}" y="{y+17}" fill="{tag_ink}" font-size="7" font-family="{MONO}" text-anchor="middle" letter-spacing="0.08em">{tag}</text>\n'
            f'        <text x="{cx:g}" y="{cy+6:g}" fill="{t["ink"]}" font-size="12" font-weight="600" font-family="{SANS}" text-anchor="middle">{name}</text>\n'
            f'        <text x="{cx:g}" y="{cy+21:g}" fill="{t["muted"]}" font-size="9" font-family="{MONO}" text-anchor="middle">{sub}</text>\n')


def legend(t, y, x1, x2, items):
    s = f'        <line x1="{x1}" y1="{y-16}" x2="{x2}" y2="{y-16}" stroke="{t["rule"]}" stroke-width="0.8"/>\n'
    x = x1
    for shape, text, width in items:
        s += shape(x, y) + f'        <text x="{x+32}" y="{y+9}" fill="{t["muted"]}" font-size="8.5" font-family="{SANS}">{text}</text>\n'
        x += width
    return s


def box(t, fill, stroke, rx=2, dash=""):
    return lambda x, y: f'        <rect x="{x}" y="{y}" width="24" height="12" rx="{rx}" fill="{fill}" stroke="{stroke}" stroke-width="1"{dash}/>\n'


def arrow_swatch(t, kind, dash=False):
    return lambda x, y: line(t, f"M {x},{y+6} H {x+24}", kind, dash)


# ────────────────────────────────────────────────────────────── architecture
def architecture(variant):
    t = TOKENS[variant]
    slug = "architecture" + ("-dark" if variant == "dark" else "")
    s = f'''    <svg viewBox="0 56 1000 444" xmlns="http://www.w3.org/2000/svg" role="img" aria-labelledby="{slug}-title {slug}-desc">
      <title id="{slug}-title">How mosint works</title>
      <desc id="{slug}-desc">Architecture: an email enters through the CLI, REST API, MCP server or Maltego and reaches the scan engine. The engine asks public sources through a 24 hour answer cache and turns their answers into an evidence graph. The graph is rendered to exports and can be saved as a snapshot; the monitor compares snapshots and rescans on a schedule.</desc>
{defs(t)}
        <!-- Arrows (behind nodes) -->
'''
    s += line(t, "M 160,248 H 214", "link")
    s += line(t, "M 376,248 H 430")
    s += line(t, "M 520,208 V 138")
    s += line(t, "M 608,104 H 702")
    s += line(t, "M 608,248 H 702", "accent")
    s += line(t, "M 804,288 V 350")
    s += line(t, "M 704,272 H 664 Q 656,272 656,280 V 376 Q 656,384 648,384 H 610")
    s += line(t, "M 432,384 H 378")
    s += line(t, "M 296,352 V 282", dash=True)
    s += "\n        <!-- Arrow labels -->\n"
    s += label(t, 187, 228, "EMAIL", t["link"])
    s += label(t, 520, 166, "ASK")
    s += label(t, 655, 84, "ON MISS")
    s += label(t, 655, 228, "FACTS", t["accent"])
    s += label(t, 804, 313, "RENDER")
    s += label(t, 656, 322, "--SAVE")
    s += label(t, 405, 364, "DIFF")
    s += label(t, 296, 311, "EVERY N HOURS")
    s += "\n        <!-- Nodes -->\n"
    s += node(t, 40, 216, 120, 64, "input", "YOU", "An email", "seed of every scan")
    s += node(t, 216, 216, 160, 64, "ext", "ENTRY", "CLI · API · MCP", "and a Maltego transform")
    s += node(t, 432, 208, 176, 80, "focal", "GO", "Scan engine", "two passes · corroborate")
    s += node(t, 432, 72, 176, 64, "store", "CACHE", "Answer cache", "24h · per provider config")
    s += node(t, 704, 72, 200, 64, "ext", "SOURCES", "Public sources", "15 providers · 12 keyless")
    s += node(t, 704, 208, 200, 80, "backend", "GRAPH", "Evidence graph", "every edge cites its source")
    s += node(t, 704, 352, 200, 64, "backend", "OUT", "Exports", "tree · html · md · json · csv")
    s += node(t, 432, 352, 176, 64, "store", "DISK", "Snapshots", "~/.mosint/scans")
    s += node(t, 216, 352, 160, 64, "backend", "JOB", "Monitor", "diff · webhook on change")
    s += "\n        <!-- Legend -->\n"
    s += legend(t, 468, 40, 960, [
        (box(t, t["accent_tint"], t["accent"]), "mosint core", 120),
        (box(t, t["backend_fill"], t["ink"]), "Component", 112),
        (box(t, t["store_fill"], t["muted"]), "On disk", 100),
        (box(t, t["ext_fill"], t["ext_stroke"]), "Interface / external", 156),
        (arrow_swatch(t, "accent"), "Evidence", 104),
        (arrow_swatch(t, "muted", True), "Scheduled", 0),
    ])
    s += "      </svg>"
    return page("mosint · Architecture", "Architecture · mosint", "How mosint works", s, t, 40 + 92 + 444 + 40)


# ────────────────────────────────────────────────────────────── lead to fact
def oval(t, x, y, w, h, name, focal=False):
    fill, stroke = (t["accent_tint"], t["accent"]) if focal else (t["ext_fill"], t["ext_stroke"])
    return (f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{h//2}" fill="{t["paper"]}"/>\n'
            f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{h//2}" fill="{fill}" stroke="{stroke}" stroke-width="1"/>\n'
            f'        <text x="{x+w/2:g}" y="{y+h/2+4:g}" fill="{t["ink"]}" font-size="12" font-weight="600" font-family="{SANS}" text-anchor="middle">{name}</text>\n')


def step(t, x, y, w, h, name, sub, focal=False):
    fill, stroke = (t["accent_tint"], t["accent"]) if focal else (t["backend_fill"], t["ink"])
    cx = x + w / 2
    return (f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" fill="{t["paper"]}"/>\n'
            f'        <rect x="{x}" y="{y}" width="{w}" height="{h}" rx="6" fill="{fill}" stroke="{stroke}" stroke-width="1"/>\n'
            f'        <text x="{cx:g}" y="{y+h/2:g}" fill="{t["ink"]}" font-size="12" font-weight="600" font-family="{SANS}" text-anchor="middle">{name}</text>\n'
            f'        <text x="{cx:g}" y="{y+h/2+14:g}" fill="{t["muted"]}" font-size="9" font-family="{MONO}" text-anchor="middle">{sub}</text>\n')


def diamond(t, cx, cy, l1, l2):
    pts = f"{cx},{cy-48} {cx+100},{cy} {cx},{cy+48} {cx-100},{cy}"
    return (f'        <polygon points="{pts}" fill="{t["paper"]}"/>\n'
            f'        <polygon points="{pts}" fill="{t["backend_fill"]}" stroke="{t["ink"]}" stroke-width="1"/>\n'
            f'        <text x="{cx}" y="{cy-2}" fill="{t["ink"]}" font-size="11" font-weight="600" font-family="{SANS}" text-anchor="middle">{l1}</text>\n'
            f'        <text x="{cx}" y="{cy+12}" fill="{t["ink"]}" font-size="11" font-weight="600" font-family="{SANS}" text-anchor="middle">{l2}</text>\n')


def leads(variant):
    t = TOKENS[variant]
    slug = "leads" + ("-dark" if variant == "dark" else "")
    s = f'''    <svg viewBox="180 24 720 716" xmlns="http://www.w3.org/2000/svg" role="img" aria-labelledby="{slug}-title {slug}-desc">
      <title id="{slug}-title">How a lead becomes a fact</title>
      <desc id="{slug}-desc">Flowchart: the first pass asks every provider in parallel. If it found usernames, the second pass looks for the same username on seven sites and adds each match as a possible lead. A lead is upgraded to observed only when that profile carries a verified link, a Keybase proof or a dev.to sign-in, back to something the email is already tied to; otherwise it stays possible. Everything ends in the evidence graph.</desc>
{defs(t)}
        <!-- Arrows (behind nodes) -->
'''
    s += line(t, "M 400,88 V 118")
    s += line(t, "M 400,168 V 198")
    s += line(t, "M 500,248 H 812 Q 820,248 820,256 V 640 Q 820,648 812,648 H 482")
    s += line(t, "M 400,296 V 326")
    s += line(t, "M 400,376 V 406")
    s += line(t, "M 500,456 H 578")
    s += line(t, "M 660,480 V 624 Q 660,632 652,632 H 482")
    s += line(t, "M 400,504 V 534", "accent")
    s += line(t, "M 400,584 V 614", "accent")
    s += "\n        <!-- Arrow labels -->\n"
    s += label(t, 540, 228, "NO", ls="0.12em")
    s += label(t, 400, 305, "YES", ls="0.12em")
    s += label(t, 540, 436, "NO", ls="0.12em")
    s += label(t, 400, 513, "YES", t["accent"], ls="0.12em")
    s += label(t, 820, 440, "NOTHING TO PIVOT ON")
    s += "\n        <!-- Nodes -->\n"
    s += oval(t, 320, 40, 160, 48, "Email in")
    s += step(t, 320, 120, 160, 48, "Pass 1 · providers", "in parallel · 10s each")
    s += diamond(t, 400, 248, "Usernames", "found?")
    s += step(t, 320, 328, 160, 48, "Pass 2 · profiles", "same name on 7 sites")
    s += diamond(t, 400, 456, "Verified link back", "to the email?")
    s += step(t, 580, 432, 160, 48, "Stays possible", "a lead, never proof")
    s += step(t, 320, 536, 160, 48, "Upgraded to observed", "Keybase · dev.to sign-in", focal=True)
    s += oval(t, 320, 616, 160, 48, "Evidence graph", focal=True)
    s += "\n        <!-- Legend -->\n"
    s += legend(t, 704, 200, 800, [
        (box(t, t["ext_fill"], t["ext_stroke"], rx=6), "Start / end", 120),
        (box(t, t["backend_fill"], t["ink"]), "Step", 88),
        (lambda x, y: f'        <polygon points="{x+12},{y} {x+24},{y+6} {x+12},{y+12} {x},{y+6}" fill="{t["backend_fill"]}" stroke="{t["ink"]}" stroke-width="1"/>\n', "Decision", 112),
        (arrow_swatch(t, "accent"), "Becomes evidence", 0),
    ])
    s += "      </svg>"
    return page("mosint · From lead to fact", "Flowchart · mosint", "How a lead becomes a fact", s, t, 40 + 92 + 716 + 40, width=800)


for variant in ("light", "dark"):
    suffix = "-dark" if variant == "dark" else ""
    (OUT / f"architecture{suffix}.html").write_text(architecture(variant))
    (OUT / f"leads{suffix}.html").write_text(leads(variant))
print("written", sorted(p.name for p in OUT.glob("*.html")))
