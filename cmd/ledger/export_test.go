package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportWorkingTree(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	write("source.md", "<example>\n```\nstart\nold text\nend\n")
	write("retired.txt", "old span\n")
	git("init", "-q")
	git("config", "core.autocrlf", "false")
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "initial")
	for _, args := range [][]string{
		{"source.md:1-2", "--note", "a-fresh"},
		{"source.md:3-5", "--note", "b-drifted", "--title", "Review <limit>"},
		{"source.md:1-1", "--note", "z-broken", "--title", "Two spans", "--note-file", "notes/a #1.md"},
		{"retired.txt:1-1", "--note", "z-broken", "--add"},
	} {
		if err := cmdBind(args); err != nil {
			t.Fatalf("bind %v: %v", args, err)
		}
	}
	write("source.md", "new first line\n<example>\n```\nstart\nlive text\nend\n")
	if err := os.Remove("retired.txt"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("reports", 0o755); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		format string
		want   []string
	}{
		{"html", []string{"<h3>a-fresh</h3>", `href="../notes/a%20%231.md"`, "&lt;example&gt;\n```"}},
		{"markdown", []string{"### a-fresh", "[Read note](../notes/a%20%231.md)", "    <example>\n    ```"}},
	} {
		t.Run(tc.format, func(t *testing.T) {
			path := filepath.Join("reports", "decisions."+tc.format)
			if err := cmdExport([]string{"--out", path, "--format", tc.format}); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			report := string(data)
			broken := strings.Index(report, "broken (1)")
			drifted := strings.Index(report, "drifted (1)")
			fresh := strings.Index(report, "fresh (1)")
			if broken < 0 || drifted <= broken || fresh <= drifted {
				t.Fatalf("expected broken, drifted, fresh groups in order:\n%s", report)
			}
			for _, want := range append(tc.want, "Two spans", "Review &lt;limit&gt;", "retired.txt",
				"Live code unavailable.", "source.md:2-2", "source.md:2-3", "source.md:4-6", "live text") {
				if !strings.Contains(report, want) {
					t.Errorf("missing %q", want)
				}
			}
			for _, old := range []string{"old span", "old text", ":0-0", "<limit>"} {
				if strings.Contains(report, old) {
					t.Errorf("unexpected %q", old)
				}
			}
		})
	}
}

func TestExportEmptyAndInvalidArguments(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := cmdExport([]string{"--out", "empty.html"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("empty.html")
	if err != nil || !strings.Contains(string(data), "<p>No decisions recorded.</p>") {
		t.Fatalf("empty HTML report: %s, %v", data, err)
	}
	for _, args := range [][]string{{"--format", "pdf"}, {"--out"}, {"--format"}, {"extra"}, {"--bad"}} {
		if err := cmdExport(args); err == nil {
			t.Errorf("accepted invalid arguments %v", args)
		}
	}
}
