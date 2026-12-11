// Command resume renders resume.yaml into a styled HTML page and,
// via headless Chromium, into a PDF.
//
//	usage:
//	  resume [build] [-o dir]   render HTML
//	  resume pdf   [-o dir]     render PDF (builds HTML first if needed)
//	  resume [-o dir]           do both
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	dataFile   = "resume.yaml" // default data file
	tmplFile   = "templates/resume.html.tmpl" // fallback template
	cssDir     = "themes"
	htmlOutput = "resume.html"
	pdfOutput  = "resume.pdf"
	defaultOut = "out"
	defaultTm  = "compact"
)

// ─── Data model ──────────────────────────────────────────────────

type Resume struct {
	Name       string            `yaml:"name"`
	Tagline    string            `yaml:"tagline"`
	Contacts   map[string]string `yaml:"contacts"`
	Summary    string            `yaml:"summary"`
	Experience []Entry           `yaml:"experience"`
	Projects   []Project         `yaml:"projects"`
	Skills     []SkillGroup      `yaml:"skills"`
	Education  []Education       `yaml:"education"`
	Languages  []string          `yaml:"languages"`
	Awards     []string          `yaml:"awards"`
}

type Entry struct {
	Role     string   `yaml:"role"`
	Company  string   `yaml:"company"`
	Location string   `yaml:"location"`
	Period   string   `yaml:"period"`
	Bullets  []string `yaml:"bullets"`
}

type Project struct {
	Name        string `yaml:"name"`
	URL         string `yaml:"url"`
	Description string `yaml:"description"`
}

type SkillGroup struct {
	Category string   `yaml:"category"`
	Items    []string `yaml:"items"`
}

type Education struct {
	Degree  string `yaml:"degree"`
	School  string `yaml:"school"`
	Period  string `yaml:"period"`
	Details string `yaml:"details"`
}

// ─── Template helpers ────────────────────────────────────────────

var funcs = template.FuncMap{
	// paras splits a multi-paragraph string on blank lines.
	"paras": func(s string) []string {
		var out []string
		for _, p := range strings.Split(s, "\n\n") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	},
	// contactHref returns a href for a contact value, or "" to render plain text.
	"contactHref": func(v string) string {
		switch {
		case strings.HasPrefix(v, "http://"), strings.HasPrefix(v, "https://"):
			return v
		case strings.Contains(v, "@") && !strings.ContainsAny(v, " \t"):
			return "mailto:" + v
		case strings.Contains(v, "."):
			return "https://" + v
		default:
			return ""
		}
	},
	// prettyURL strips the scheme and trailing slash for display.
	"prettyURL": func(v string) string {
		v = strings.TrimPrefix(v, "https://")
		v = strings.TrimPrefix(v, "http://")
		return strings.TrimSuffix(v, "/")
	},
	"join": strings.Join,
}

// ─── Rendering ───────────────────────────────────────────────────

// themeFiles resolves the template and stylesheet for a theme.
// A theme is themes/<name>.css plus, optionally, its own markup in
// templates/<name>.html.tmpl; otherwise the base template is used.
func themeFiles(theme string) (tmplPath, cssPath string, err error) {
	cssPath = filepath.Join(cssDir, theme+".css")
	if _, err = os.Stat(cssPath); err != nil {
		return "", "", fmt.Errorf("unknown theme %q (looking for %s)", theme, cssPath)
	}
	tmplPath = filepath.Join("templates", theme+".html.tmpl")
	if _, err := os.Stat(tmplPath); err != nil {
		tmplPath = tmplFile
	}
	return tmplPath, cssPath, nil
}

func render(outDir, theme, dataPath string) (string, error) {
	raw, err := os.ReadFile(dataPath)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", dataPath, err)
	}
	var r Resume
	if err := yaml.Unmarshal(raw, &r); err != nil {
		return "", fmt.Errorf("parsing %s: %w", dataPath, err)
	}

	tmplPath, cssPath, err := themeFiles(theme)
	if err != nil {
		return "", err
	}
	tpl, err := template.New(filepath.Base(tmplPath)).Funcs(funcs).ParseFiles(tmplPath)
	if err != nil {
		return "", fmt.Errorf("parsing template: %w", err)
	}
	css, err := os.ReadFile(cssPath)
	if err != nil {
		return "", fmt.Errorf("reading stylesheet: %w", err)
	}

	var buf bytes.Buffer
	data := struct {
		Resume Resume
		CSS    template.CSS
	}{r, template.CSS(css)}
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	htmlPath := filepath.Join(outDir, htmlOutput)
	if err := os.WriteFile(htmlPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return htmlPath, nil
}

// ─── PDF via headless Chromium ───────────────────────────────────

func findChromium() (string, error) {
	names := []string{
		"chromium-browser", "chromium", "google-chrome",
		"google-chrome-stable", "chrome",
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	paths := []string{
		"/opt/google/chrome/chrome",
		"/usr/lib/chromium/chromium",
		"/usr/local/bin/chromium",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chromium/Chrome found in PATH (needed for PDF generation)")
}

func makePDF(htmlPath, outDir string) (string, error) {
	bin, err := findChromium()
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(htmlPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	pdfPath := filepath.Join(outDir, pdfOutput)

	// --headless=new for older builds; plain --headless as fallback
	// (on recent Chromium both are the same mode).
	base := []string{
		"--no-sandbox", "--disable-gpu", "--hide-scrollbars",
		"--no-pdf-header-footer",
		"--print-to-pdf=" + pdfPath,
		"file://" + abs,
	}
	attempts := [][]string{
		append([]string{"--headless=new"}, base...),
		append([]string{"--headless"}, base...),
	}

	var lastErr error
	for _, args := range attempts {
		out, err := exec.Command(bin, args...).CombinedOutput()
		if err == nil {
			if _, statErr := os.Stat(pdfPath); statErr == nil {
				return pdfPath, nil
			}
		}
		lastErr = fmt.Errorf("chromium: %v\n%s", err, out)
	}
	return "", lastErr
}

// ─── CLI ─────────────────────────────────────────────────────────

func parseOut(args []string) (out, theme, dataPath string) {
	fs := flag.NewFlagSet("resume", flag.ContinueOnError)
	outP := fs.String("o", defaultOut, "output directory")
	themeP := fs.String("theme", defaultTm, "theme: name of themes/<name>.css")
	dataP := fs.String("f", dataFile, "resume data file (YAML)")
	fs.Parse(args) // parse errors were already reported
	return *outP, *themeP, *dataP
}

func runBuild(args []string) error {
	out, theme, data := parseOut(args)
	path, err := render(out, theme, data)
	if err != nil {
		return err
	}
	fmt.Printf("✔ wrote %s (theme: %s)\n", path, theme)
	return nil
}

func runPDF(args []string) error {
	out, theme, data := parseOut(args)
	htmlPath := filepath.Join(out, htmlOutput)
	if _, err := os.Stat(htmlPath); err != nil {
		fmt.Println("no HTML found, building first…")
		htmlPath, err = render(out, theme, data)
		if err != nil {
			return err
		}
	}
	path, err := makePDF(htmlPath, out)
	if err != nil {
		return err
	}
	fmt.Printf("✔ wrote %s\n", path)
	return nil
}

func runAll(args []string) error {
	out, theme, data := parseOut(args)
	htmlPath, err := render(out, theme, data)
	if err != nil {
		return err
	}
	fmt.Printf("✔ wrote %s (theme: %s)\n", htmlPath, theme)
	path, err := makePDF(htmlPath, out)
	if err != nil {
		return err
	}
	fmt.Printf("✔ wrote %s\n", path)
	return nil
}

func usage() {
	fmt.Print(`resume — generate resume.html and resume.pdf from resume.yaml

usage:
  resume [build] [-f file] [-theme name] [-o dir]   render HTML
  resume pdf   [-f file] [-theme name] [-o dir]     render PDF (builds HTML first if needed)
  resume [-f file] [-theme name] [-o dir]           do both

flags:
  -f <file>     resume data file in YAML (default: resume.yaml)
  -theme <name> theme: name of themes/<name>.css (default: compact)
  -o <dir>      output directory (default: out)

themes live in themes/<name>.css; a theme may also ship its own
markup in templates/<name>.html.tmpl
`)
}

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}

	var err error
	switch cmd {
	case "build":
		err = runBuild(args[1:])
	case "pdf":
		err = runPDF(args[1:])
	case "help", "-h", "--help":
		usage()
		return
	case "":
		err = runAll(args)
	default:
		if strings.HasPrefix(cmd, "-") { // "resume -theme x -o out" — treat as runAll
			err = runAll(args)
			break
		}
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "✘ %v\n", err)
		os.Exit(1)
	}
}
