package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/Din-es/Ledger_c/internal/ledger"
)

//go:embed report.html
var reportHTML string

type decision struct {
	Title, NoteURL string
	Anchors        []ledger.Report
}

type section struct {
	Status    string
	Decisions []decision
}

func cmdExport(args []string) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // main prints the returned error.
	format := flags.String("format", "html", "html or markdown")
	out := flags.String("out", "", "output file (default stdout)")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			usage()
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q, use --out FILE to write a report", flags.Arg(0))
	}
	if *format != "html" && *format != "markdown" {
		return fmt.Errorf("unknown format %q, use html or markdown", *format)
	}

	records, skipped, err := ledger.AllRecords()
	if err != nil {
		return err
	}
	warnSkipped(skipped)
	sections, err := reportSections(records, filepath.Dir(*out))
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if *format == "markdown" {
		writeMarkdown(&buf, sections)
	} else {
		t, err := template.New("report").Funcs(template.FuncMap{
			"location": location, "join": strings.Join,
		}).Parse(reportHTML)
		if err != nil {
			return err
		}
		if err := t.Execute(&buf, sections); err != nil {
			return err
		}
	}
	if *out != "" {
		return os.WriteFile(*out, buf.Bytes(), 0o644)
	}
	_, err = buf.WriteTo(os.Stdout)
	return err
}

// Keep a decision's anchors together under the worst status among them.
// AllRecords supplies the order within each section.
func reportSections(records []*ledger.LinkRecord, dir string) ([]section, error) {
	base, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	groups := make(map[string][]decision)
	for _, r := range records {
		d := decision{Title: r.Title, Anchors: r.Reports()}
		if len(d.Anchors) == 0 {
			continue
		}
		if d.Title == "" {
			d.Title = r.ID
		}
		if r.Note != "" {
			path, err := filepath.Abs(filepath.FromSlash(r.Note))
			if err != nil {
				return nil, err
			}
			rel, err := filepath.Rel(base, path)
			if err != nil {
				return nil, fmt.Errorf("link note %q from %q: %w", r.Note, dir, err)
			}
			d.NoteURL = (&url.URL{Path: filepath.ToSlash(rel)}).String()
		}
		status := ledger.StatusFresh
		for _, a := range d.Anchors {
			if a.Status == ledger.StatusBroken {
				status = ledger.StatusBroken
				break
			}
			if a.Status == ledger.StatusDrifted {
				status = ledger.StatusDrifted
			}
		}
		groups[status] = append(groups[status], d)
	}
	var sections []section
	for _, status := range []string{ledger.StatusBroken, ledger.StatusDrifted, ledger.StatusFresh} {
		if len(groups[status]) > 0 {
			sections = append(sections, section{status, groups[status]})
		}
	}
	return sections, nil
}

func location(a ledger.Report) string {
	if a.Status == ledger.StatusBroken {
		return a.File
	}
	return fmt.Sprintf("%s:%d-%d", a.File, a.Range[0], a.Range[1])
}

var mdText = strings.NewReplacer(
	"\r", " ", "\n", " ", "\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_",
	"[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "&", "&amp;",
)

func writeMarkdown(buf *bytes.Buffer, sections []section) {
	fmt.Fprintln(buf, "# Decision report")
	if len(sections) == 0 {
		fmt.Fprintln(buf, "\nNo decisions recorded.")
	}
	for _, group := range sections {
		fmt.Fprintf(buf, "\n## %s (%d)\n", group.Status, len(group.Decisions))
		for _, d := range group.Decisions {
			fmt.Fprintf(buf, "\n### %s\n", mdText.Replace(d.Title))
			if d.NoteURL != "" {
				fmt.Fprintf(buf, "\n[Read note](%s)\n", d.NoteURL)
			}
			for _, a := range d.Anchors {
				fmt.Fprintf(buf, "\n**%s** %s\n\n", a.Status, mdText.Replace(location(a)))
				if len(a.Code) == 0 {
					fmt.Fprintln(buf, "Live code unavailable.")
				}
				// Indent so even a Markdown source file can contain arbitrary fences.
				for _, line := range a.Code {
					fmt.Fprintln(buf, "    "+line)
				}
			}
		}
	}
}
