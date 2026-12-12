# README diagrams

Editorial SVG diagrams for the project README, drawn with the
[diagram-design](https://github.com/cathrynlavery/diagram-design) grammar and
mosint's brand tokens (the logo's lime as the accent, light and dark variants).

| Diagram | Source | Exported to |
|---|---|---|
| Architecture | `architecture.html`, `architecture-dark.html` | `static/architecture.png`, `static/architecture-dark.png` |
| From lead to fact | `leads.html`, `leads-dark.html` | `static/leads.png`, `static/leads-dark.png` |

## Regenerate

```bash
python3 docs/diagrams/generate.py   # rewrites the four HTML files
docs/diagrams/render.sh             # screenshots each page at 2x into static/ (needs Chrome)
```

The HTML files are self-contained (inline SVG, Google Fonts only) and open
directly in a browser. Edit `generate.py`, not the HTML. Set `CHROME` if
Chrome is not at its default macOS path.
