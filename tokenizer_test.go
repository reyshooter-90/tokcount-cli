package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenizeReader(t *testing.T) {
	stats, err := TokenizeReader(strings.NewReader("hello, world!\nGo 1.22\n"))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Lines != 2 {
		t.Fatalf("lines = %d", stats.Lines)
	}
	if stats.Words != 5 {
		t.Fatalf("words = %d", stats.Words)
	}
	if stats.Punctuation != 3 {
		t.Fatalf("punctuation = %d", stats.Punctuation)
	}
	if stats.Tokens != 8 {
		t.Fatalf("tokens = %d", stats.Tokens)
	}
}

func TestTokenizeLongLine(t *testing.T) {
	input := strings.Repeat("abc ", 20000)
	stats, err := TokenizeReader(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if stats.Lines != 1 || stats.Words != 20000 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestParseOptions(t *testing.T) {
	opts, paths, err := parseOptions([]string{"corpus/", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.JSON || len(paths) != 1 || paths[0] != "corpus/" {
		t.Fatalf("opts=%+v paths=%v", opts, paths)
	}
	if _, _, err := parseOptions(nil); err == nil {
		t.Fatal("expected path error")
	}
	if _, _, err := parseOptions([]string{"--bogus"}); err == nil {
		t.Fatal("expected flag error")
	}
}

func TestSummarizePaths(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha beta\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.txt"), []byte("gamma!\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := summarizePaths([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Files) != 2 {
		t.Fatalf("files = %d", len(report.Files))
	}
	if report.Totals.Lines != 2 || report.Totals.Tokens != 4 {
		t.Fatalf("totals = %+v", report.Totals)
	}
}

func TestWriteJSON(t *testing.T) {
	report := Report{
		Files:  []FileSummary{{Path: "a.txt", Bytes: 4, Lines: 1, Tokens: 1, Words: 1}},
		Totals: Totals{Bytes: 4, Lines: 1, Tokens: 1, Words: 1},
	}
	var buf bytes.Buffer
	if err := writeJSON(&buf, report); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(buf.Bytes()) {
		t.Fatal("invalid json")
	}
}
