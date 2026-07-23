package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

type FileSummary struct {
	Path        string `json:"path"`
	Bytes       int64  `json:"bytes"`
	Lines       int    `json:"lines"`
	Tokens      int    `json:"tokens"`
	Words       int    `json:"words"`
	Punctuation int    `json:"punctuation"`
}

type Totals struct {
	Bytes       int64 `json:"bytes"`
	Lines       int   `json:"lines"`
	Tokens      int   `json:"tokens"`
	Words       int   `json:"words"`
	Punctuation int   `json:"punctuation"`
}

type Report struct {
	Files  []FileSummary `json:"files"`
	Totals Totals        `json:"totals"`
}

func summarizePaths(paths []string) (Report, error) {
	files, err := collectFiles(paths)
	if err != nil {
		return Report{}, err
	}
	report := Report{Files: make([]FileSummary, 0, len(files))}
	for _, path := range files {
		summary, err := summarizeFile(path)
		if err != nil {
			return Report{}, err
		}
		report.Files = append(report.Files, summary)
		report.Totals.Bytes += summary.Bytes
		report.Totals.Lines += summary.Lines
		report.Totals.Tokens += summary.Tokens
		report.Totals.Words += summary.Words
		report.Totals.Punctuation += summary.Punctuation
	}
	return report, nil
}

func collectFiles(paths []string) ([]string, error) {
	seen := map[string]bool{}
	var files []string
	add := func(path string) {
		if !seen[path] {
			seen[path] = true
			files = append(files, path)
		}
	}
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if info.Mode().IsRegular() {
				add(root)
				continue
			}
			return nil, fmt.Errorf("%s is not a regular file", root)
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type().IsRegular() {
				add(path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

func summarizeFile(path string) (FileSummary, error) {
	info, err := os.Stat(path)
	if err != nil {
		return FileSummary{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return FileSummary{}, err
	}
	defer f.Close()
	stats, err := TokenizeReader(f)
	if err != nil {
		return FileSummary{}, fmt.Errorf("%s: %w", path, err)
	}
	return FileSummary{
		Path:        filepath.ToSlash(path),
		Bytes:       info.Size(),
		Lines:       stats.Lines,
		Tokens:      stats.Tokens,
		Words:       stats.Words,
		Punctuation: stats.Punctuation,
	}, nil
}

func writeJSON(w io.Writer, report Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func writeTable(w io.Writer, report Report) error {
	if _, err := fmt.Fprintln(w, "FILE\tBYTES\tLINES\tTOKENS"); err != nil {
		return err
	}
	for _, f := range report.Files {
		if _, err := fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", f.Path, f.Bytes, f.Lines, f.Tokens); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "TOTAL\t%d\t%d\t%d\n", report.Totals.Bytes, report.Totals.Lines, report.Totals.Tokens)
	return err
}
