package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestJSONReportShape(t *testing.T) {
	report := Report{
		Files:  []FileSummary{{Path: "corpus/a.txt", Bytes: 12, Lines: 1, Tokens: 2, Words: 2}},
		Totals: Totals{Bytes: 12, Lines: 1, Tokens: 2, Words: 2},
	}
	var buf bytes.Buffer
	if err := writeJSON(&buf, report); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded["files"]; !ok {
		t.Fatal("missing files key")
	}
	if _, ok := decoded["totals"]; !ok {
		t.Fatal("missing totals key")
	}
}
