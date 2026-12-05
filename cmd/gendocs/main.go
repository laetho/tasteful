// Command gendocs generates the Tasteful documentation and agent skill from
// the CUE design-system metadata in ./cues.
//
// It evaluates the Render structure (cue eval -e Render ./cues --out json),
// parses it, and writes:
//
//	docs/index.md                      overview + component + token reference
//	docs/components/<name>.md          per-component documentation
//	agent-skills/go-tasteful/SKILL.md agent skill (CUE-driven)
//	agent-skills/go-tasteful/references/<name>.md
//
// Usage (from the module root):
//
//	go run ./cmd/gendocs
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Render mirrors the CUE Render structure.
type Render struct {
	Tokens     Tokens               `json:"tokens"`
	Components map[string]Component `json:"components"`
	Docs       map[string]DocBlock  `json:"docs"`
	Guide      GuideBlock           `json:"guide"`
}

// GuideBlock mirrors the CUE Guide structure.
type GuideBlock struct {
	Title    string       `json:"title"`
	Intro    string       `json:"intro"`
	Sections []DocSection `json:"sections"`
}

type Tokens struct {
	Colors     map[string]Color    `json:"colors"`
	Radii      map[string]Token    `json:"radii"`
	Spacing    map[string]Token    `json:"spacing"`
	Motion     map[string]Duration `json:"motion"`
	Typography struct {
		FontFamily      string          `json:"fontFamily"`
		BaseSize        float64         `json:"baseSize"`
		Sizes           map[string]Size `json:"sizes"`
		EyebrowTracking float64         `json:"eyebrowTracking"`
		DisabledOpacity float64         `json:"disabledOpacity"`
	} `json:"typography"`
}

type Size struct {
	Name        string  `json:"name"`
	Value       float64 `json:"value"`
	Description string  `json:"description"`
}

type Duration struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

type Color struct {
	Name        string `json:"name"`
	Light       string `json:"light"`
	Dark        string `json:"dark"`
	Description string `json:"description"`
}

type Token struct {
	Name        string `json:"name"`
	Light       string `json:"light"`
	Dark        string `json:"dark"`
	Description string `json:"description"`
}

type Prop struct {
	Type        string   `json:"type"`
	Optional    bool     `json:"optional"`
	Values      []string `json:"values"`
	Description string   `json:"description"`
}

type Component struct {
	Name    string          `json:"name"`
	Tag     string          `json:"tag"`
	Painter string          `json:"painter"`
	Package string          `json:"package"`
	Props   map[string]Prop `json:"props"`
}

type DocBlock struct {
	Title    string       `json:"title"`
	Summary  string       `json:"summary"`
	Sections []DocSection `json:"sections"`
}

type DocSection struct {
	Heading string `json:"heading"`
	Body    string `json:"body"`
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fatal(err)
	}

	data, err := evalCUE(root)
	if err != nil {
		fatal(err)
	}

	var r Render
	if err := json.Unmarshal(data, &r); err != nil {
		fatalf("parse cue output: %v", err)
	}

	if err := writeDocs(root, r); err != nil {
		fatal(err)
	}
	if err := writeSkill(root, r); err != nil {
		fatal(err)
	}

	fmt.Printf("gendocs: wrote docs/ and agent-skills/go-tasteful/ (%d components)\n", len(r.Components))
}

// evalCUE runs `cue eval -e Render ./cues --out json` in root.
func evalCUE(root string) ([]byte, error) {
	cmd := exec.Command("cue", "eval", "-e", "Render", "./cues", "--out", "json")
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("cue eval: %w", err)
	}
	return out.Bytes(), nil
}

func writeDocs(root string, r Render) error {
	docsDir := filepath.Join(root, "docs")
	compDir := filepath.Join(docsDir, "components")
	if err := os.MkdirAll(compDir, 0o755); err != nil {
		return err
	}

	names := sortedNames(r.Components)

	// Per-component docs.
	for _, name := range names {
		comp := r.Components[name]
		doc := r.Docs[name]
		content := renderComponentDoc(comp, doc)
		if err := os.WriteFile(filepath.Join(compDir, name+".md"), []byte(content), 0o644); err != nil {
			return err
		}
	}

	// Index.
	index := renderIndex(r, names)
	if err := os.WriteFile(filepath.Join(docsDir, "index.md"), []byte(index), 0o644); err != nil {
		return err
	}

	// Getting-started guide.
	guide := renderGuide(r.Guide)
	if err := os.WriteFile(filepath.Join(docsDir, "getting-started.md"), []byte(guide), 0o644); err != nil {
		return err
	}
	return nil
}

// renderGuide renders the getting-started guide.
func renderGuide(g GuideBlock) string {
	var b strings.Builder
	title := g.Title
	if title == "" {
		title = "Getting started"
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	if g.Intro != "" {
		fmt.Fprintf(&b, "%s\n\n", g.Intro)
	}
	for _, s := range g.Sections {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", s.Heading, s.Body)
	}
	return b.String()
}

func renderComponentDoc(comp Component, doc DocBlock) string {
	var b strings.Builder
	title := doc.Title
	if title == "" {
		title = titleFromName(comp.Name)
	}
	fmt.Fprintf(&b, "# %s\n\n", title)
	if doc.Summary != "" {
		fmt.Fprintf(&b, "%s\n\n", doc.Summary)
	}
	pkg := comp.Package
	if pkg == "" {
		pkg = "github.com/gogpu/ui/core/" + comp.Tag
	}
	fmt.Fprintf(&b, "**Painter:** `%s`\n\n", comp.Painter)
	fmt.Fprintf(&b, "**Package:** `%s`\n\n", pkg)

	if len(comp.Props) > 0 {
		b.WriteString("## Props\n\n")
		props := sortedProps(comp.Props)
		b.WriteString("| Prop | Type | Optional | Description |\n")
		b.WriteString("| --- | --- | --- | --- |\n")
		for _, p := range props {
			prop := comp.Props[p]
			opt := "yes"
			if !prop.Optional {
				opt = "no"
			}
			values := ""
			if len(prop.Values) > 0 {
				values = " (" + strings.Join(prop.Values, ", ") + ")"
			}
			fmt.Fprintf(&b, "| `%s` | `%s`%s | %s | %s |\n", p, prop.Type, values, opt, prop.Description)
		}
		b.WriteString("\n")
	}

	if len(doc.Sections) > 0 {
		for _, s := range doc.Sections {
			fmt.Fprintf(&b, "## %s\n\n%s\n\n", s.Heading, s.Body)
		}
	}
	return b.String()
}

func renderIndex(r Render, names []string) string {
	var b strings.Builder
	b.WriteString("# Tasteful Component Design System for `gogpu/ui`\n\n")
	b.WriteString("A component design system for `gogpu/ui`: a violet accent, soft purple surfaces, and a compact Assistant type scale.\n\n")
	b.WriteString("Start with the [getting-started guide](getting-started.md).\n\n")

	b.WriteString("## Components\n\n")
	b.WriteString("| Component | Painter | Package |\n")
	b.WriteString("| --- | --- | --- |\n")
	for _, name := range names {
		comp := r.Components[name]
		fmt.Fprintf(&b, "| [%s](components/%s.md) | `%s` | `core/%s` |\n", name, name, comp.Painter, comp.Tag)
	}
	b.WriteString("\n")

	b.WriteString("## Color Tokens\n\n")
	b.WriteString("| Token | Light | Dark | Description |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	for _, name := range sortedNames(r.Tokens.Colors) {
		c := r.Tokens.Colors[name]
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %s |\n", c.Name, c.Light, c.Dark, c.Description)
	}
	b.WriteString("\n")

	b.WriteString("## Typography\n\n")
	fmt.Fprintf(&b, "Font family `%s`, base size %gpx.\n\n", r.Tokens.Typography.FontFamily, r.Tokens.Typography.BaseSize)
	if len(r.Tokens.Typography.Sizes) > 0 {
		b.WriteString("| Size | Value | Description |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, name := range sortedNames(r.Tokens.Typography.Sizes) {
			s := r.Tokens.Typography.Sizes[name]
			fmt.Fprintf(&b, "| `%s` | %gpx | %s |\n", s.Name, s.Value, s.Description)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Eyebrow labels track %gpx. Disabled controls render at %g opacity.\n\n",
		r.Tokens.Typography.EyebrowTracking, r.Tokens.Typography.DisabledOpacity)

	if len(r.Tokens.Motion) > 0 {
		b.WriteString("## Motion\n\n")
		b.WriteString("| Token | Duration | Description |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, name := range sortedNames(r.Tokens.Motion) {
			m := r.Tokens.Motion[name]
			fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", m.Name, m.Value, m.Description)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Radii\n\n")
	b.WriteString("| Token | Value | Description |\n")
	b.WriteString("| --- | --- | --- |\n")
	for _, name := range sortedNames(r.Tokens.Radii) {
		t := r.Tokens.Radii[name]
		fmt.Fprintf(&b, "| `%s` | `%s` | %s |\n", t.Name, t.Light, t.Description)
	}
	b.WriteString("\n")
	return b.String()
}

func writeSkill(root string, r Render) error {
	skillDir := filepath.Join(root, "agent-skills", "go-tasteful")
	refDir := filepath.Join(skillDir, "references")
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		return err
	}

	names := sortedNames(r.Components)

	// SKILL.md
	skill := renderSkill(r, names)
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(skill), 0o644); err != nil {
		return err
	}

	// Per-component references.
	for _, name := range names {
		comp := r.Components[name]
		doc := r.Docs[name]
		ref := renderComponentDoc(comp, doc)
		if err := os.WriteFile(filepath.Join(refDir, name+".md"), []byte(ref), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func renderSkill(r Render, names []string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("name: go-tasteful\n")
	b.WriteString("description: Use the Tasteful Component Design System for gogpu/ui. Provides a theme (theme package) and styled component constructors (component). Trigger when building interfaces with gogpu/ui in the Tasteful design language.\n")
	b.WriteString("---\n\n")
	b.WriteString("# go-tasteful\n\n")
	b.WriteString("The Tasteful Component Design System for `gogpu/ui`: a violet accent, soft purple surfaces, and a compact Assistant type scale.\n\n")

	b.WriteString("## Overview\n\n")
	b.WriteString("- Module: `github.com/laetho/tasteful`\n")
	b.WriteString("- Theme package: `github.com/laetho/tasteful/theme`\n")
	b.WriteString("- Component package: `github.com/laetho/tasteful/component`\n")
	fmt.Fprintf(&b, "- Components: %d\n\n", len(names))

	b.WriteString("## Getting started\n\n")
	b.WriteString("```go\n")
	b.WriteString("import (\n")
	b.WriteString("\t\"github.com/laetho/tasteful/component\"\n")
	b.WriteString("\t\"github.com/laetho/tasteful/theme\"\n")
	b.WriteString("\t\"github.com/gogpu/ui/core/button\"\n")
	b.WriteString(")\n\n")
	b.WriteString("theme := tasteful.New()\n")
	b.WriteString("btn := component.Button(theme, button.TextOpt(\"Submit\"), button.VariantOpt(button.Filled))\n")
	b.WriteString("```\n\n")

	b.WriteString("## Usage rules\n\n")
	b.WriteString("- Find a component in the table below and read `references/<component>.md`.\n")
	b.WriteString("- Pass a `*tasteful.Theme` (or nil for the default light palette) as the first argument to each constructor.\n")
	b.WriteString("- Any painter option you pass overrides the default Tasteful painter.\n")
	b.WriteString("- Use `theme.AsTheme()` to register the theme with `app.WithTheme`.\n\n")

	b.WriteString("## Components\n\n")
	b.WriteString("| Component | Constructor | Reference |\n")
	b.WriteString("| --- | --- | --- |\n")
	for _, name := range names {
		fmt.Fprintf(&b, "| %s | `component.%s(theme, opts...)` | [references/%s.md](references/%s.md) |\n", name, strings.Title(name), name, name)
	}
	b.WriteString("\n")
	return b.String()
}

func sortedNames[T any](m map[string]T) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func sortedProps(m map[string]Prop) []string {
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gendocs:", err)
	os.Exit(1)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gendocs: "+format+"\n", args...)
	os.Exit(1)
}

// titleFromName derives a display title from a component key.
func titleFromName(name string) string {
	if name == "" {
		return ""
	}
	r := []rune(name)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}
