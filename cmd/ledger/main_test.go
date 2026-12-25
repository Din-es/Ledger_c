package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Din-es/Ledger_c/internal/ledger"
)

func TestParseWhyLocation(t *testing.T) {
	for _, tc := range []struct {
		name           string
		location, file string
		start, end     int
		wantErr        bool
	}{
		{name: "whole file", location: "file.go", file: "file.go"},
		{name: "single line", location: "file.go:12", file: "file.go", start: 12, end: 12},
		{name: "line range", location: "file.go:10-40", file: "file.go", start: 10, end: 40},
		{name: "descending range", location: "file.go:40-10", wantErr: true},
		{name: "zero line", location: "file.go:0", wantErr: true},
		{name: "missing range end", location: "file.go:10-", wantErr: true},
		{name: "empty location", location: "", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, start, end, err := parseWhyLocation(tc.location)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseWhyLocation(%q) unexpectedly succeeded", tc.location)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseWhyLocation(%q): %v", tc.location, err)
			}
			if file != tc.file || start != tc.start || end != tc.end {
				t.Fatalf("parseWhyLocation(%q) = %q, %d, %d; want %q, %d, %d", tc.location, file, start, end, tc.file, tc.start, tc.end)
			}
		})
	}
}

func TestCmdUnbindRemovesOnlyRecord(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })

	rec := &ledger.LinkRecord{ID: "retired", Note: "docs/decisions/retired.md"}
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(rec.Note), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec.Note, []byte("keep this history\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := cmdUnbind([]string{"retired"}); err != nil {
		t.Fatalf("cmdUnbind: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ledger.LedgerDir, "retired.json")); !os.IsNotExist(err) {
		t.Fatalf("record remains after unbind: %v", err)
	}
	if _, err := os.Stat(rec.Note); err != nil {
		t.Fatalf("unbind removed rationale: %v", err)
	}
}

func TestCmdUnbindOneAnchor(t *testing.T) {
	t.Chdir(t.TempDir())
	keep := ledger.Anchor{File: "file.go", Range: [2]int{12, 15}}
	old := ledger.Anchor{File: "file.go", Range: [2]int{23, 25}}
	wider := ledger.Anchor{File: "file.go", Range: [2]int{23, 28}}
	rec := ledger.LinkRecord{
		ID: "limit", Title: "Batch limit", Note: "limit.md", Created: "2026-01-01",
		Anchors: []ledger.Anchor{keep, old, wider},
	}
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec.Note, []byte("history"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := cmdUnbind([]string{"limit", "--anchor", "2"}); err != nil {
		t.Fatal(err)
	}
	got, err := ledger.Load(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	rec.Anchors = []ledger.Anchor{keep, wider}
	if !reflect.DeepEqual(*got, rec) {
		t.Fatalf("after removing the old span, got %+v, want %+v", *got, rec)
	}
	if body, err := os.ReadFile(rec.Note); err != nil || string(body) != "history" {
		t.Fatalf("rationale changed: %q, %v", body, err)
	}
}

func TestCmdUnbindInvalidAnchorKeepsRecord(t *testing.T) {
	t.Chdir(t.TempDir())
	rec := ledger.LinkRecord{ID: "limit", Anchors: []ledger.Anchor{{File: "file.go"}}}
	if err := rec.Save(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"limit", "--anchor"}, {"limit", "--anchor", "bad"}, {"limit", "--anchor", "-1"},
		{"limit", "--anchor", "0"}, {"limit", "--anchor", "2"}, {"limit", "--other", "1"},
		{"limit", "--anchor", "1", "extra"}, {"limit", "--anchor", "1"}, // last anchor
	} {
		if err := cmdUnbind(args); err == nil {
			t.Errorf("unbind %v succeeded", args)
		}
		got, err := ledger.Load(rec.ID)
		if err != nil || !reflect.DeepEqual(got, &rec) {
			t.Fatalf("unbind %v changed the record: %+v, %v", args, got, err)
		}
	}
}

func TestCmdUnbindUnknownDecision(t *testing.T) {
	if err := cmdUnbind([]string{"missing"}); err == nil {
		t.Fatal("cmdUnbind succeeded for a missing decision")
	}
}

func TestCmdUnbindRejectsPathLikeID(t *testing.T) {
	for _, id := range []string{"", ".", "..", "../outside", `..\\outside`} {
		if err := cmdUnbind([]string{id}); err == nil {
			t.Fatalf("cmdUnbind(%q) accepted a path-like id", id)
		}
	}
}

// short() is used both for real commit SHAs and for whatever the user passed to
// `verify --since`. It used to truncate anything over 7 characters, so a branch
// name came back mangled in the gate's own output: "baseline" printed as
// "baselin", and "origin/main" — the form the CI docs recommend — printed as
// "origin/", which reads as though the gate diffed against the wrong ref.
func TestShortOnlyAbbreviatesRealSHAs(t *testing.T) {
	const sha = "78dbbdf762cefc950f2832f73513926203791e72"

	for _, tc := range []struct {
		in, want string
	}{
		{sha, "78dbbdf"},                  // a real SHA still abbreviates
		{strings.ToUpper(sha), "78DBBDF"}, // uppercase hex is still a SHA
		{"origin/main", "origin/main"},    // the ref the CI guide documents
		{"baseline", "baseline"},          // the case that exposed this
		{"main", "main"},                  // short refs were never affected
		{"HEAD~3", "HEAD~3"},              // revision syntax survives
		{"release/2026-01-candidate", "release/2026-01-candidate"},
		{"", ""},
	} {
		if got := short(tc.in); got != tc.want {
			t.Errorf("short(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
