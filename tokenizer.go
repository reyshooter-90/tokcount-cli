package main

import (
	"bufio"
	"io"
)

type TokenStats struct {
	Lines       int
	Tokens      int
	Words       int
	Punctuation int
}

func TokenizeReader(r io.Reader) (TokenStats, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	var stats TokenStats
	for scanner.Scan() {
		stats.Lines++
		tokenizeLine(scanner.Bytes(), &stats)
	}
	if err := scanner.Err(); err != nil {
		return stats, err
	}
	return stats, nil
}

func tokenizeLine(line []byte, stats *TokenStats) {
	inWord := false
	for _, b := range line {
		switch {
		case isWordByte(b):
			if !inWord {
				stats.Words++
				stats.Tokens++
				inWord = true
			}
		case isSpaceByte(b):
			inWord = false
		default:
			stats.Punctuation++
			stats.Tokens++
			inWord = false
		}
	}
}

func isWordByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b >= 0x80
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n' || b == '\v' || b == '\f'
}
