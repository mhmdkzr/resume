# resume

A tiny resume generator: edit a YAML file, get a styled HTML page and an A4 PDF.

```
resume.yaml → templates + themes/compact.css → out/resume.html → out/resume.pdf
```

PDF rendering is done by headless Chromium honoring the print CSS in the theme
(`@page` size/margins, page-break rules), so what you see in the browser preview
is what lands in the PDF.

## Usage

Requires [Go](https://go.dev) and Chromium or Chrome on `PATH`.

```sh
go build -o resume .      # once

./resume                  # build HTML + PDF from resume.yaml
./resume build            # HTML only
./resume pdf              # PDF only (builds HTML if missing)
```

Flags (work with every command):

```sh
-f resume.data.yaml       # data file (default: resume.yaml)
-theme classic            # theme: any themes/<name>.css
-o out                    # output directory (default: out)
```

## Data format

`resume.yaml` is the single source of truth; sections left out simply don't
render. See [`sample.yaml`](sample.yaml) for a filled-in example and
[`resume.schema.json`](resume.schema.json) for the full field reference.

Quick sketch:

```yaml
name: "Jane Doe"
tagline: "Backend Engineer"
contacts:
  email: "jane@example.com"
  github: "github.com/janedoe"
summary: |
  One or two short paragraphs.

experience:
  - role: "Software Engineer"
    company: "Acme"
    period: "Jan 2023 – Present"
    bullets:
      - "Did the thing; it measurably worked."
skills:
  - category: "Languages"
    items: ["Go", "Rust"]
projects:
  - name: "Project"
    url: "github.com/you/project"
    description: "What it is and why it's interesting."
```

## Themes

A theme is a stylesheet in `themes/<name>.css`; a theme may also ship its own
markup in `templates/<name>.html.tmpl` for layouts the base template can't
express. In the browser, the HTML output renders at exact A4 geometry with
faint page-boundary guides, so line breaks match the PDF.

## Editor validation

`resume.yaml` is validated in the editor against `resume.schema.json` via the
`# yaml-language-server: $schema=` modeline (works in Zed, VS Code, and any
yaml-language-server consumer).

## Personalization

This tiny Go CLI tool is mostly vibe-coded. Feel free to fork and modify it to
your liking. Simply ask your agent to customize it to your liking.
