package main

import (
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
