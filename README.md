# tokcount-cli

Small Go utility for estimating token counts across a text corpus. It is meant for quick sizing checks before chunking or embedding text, not for billing or exact model tokenization.

## Behavior

- Walks files and directories, skipping `.git` and non-regular files.
- Counts words as runs of ASCII letters, digits, underscores, and bytes above `0x7f`.
- Counts each punctuation byte as one token; whitespace separates tokens.
- Reports bytes, lines, tokens, words, and punctuation per file plus totals.
- `--json` prints a stable JSON object; default output is tab-separated.

## Usage

```sh
go install github.com/reyshooter-90/tokcount-cli@latest
tokcount corpus/ --json
```

```json
{
  "files": [
    {
      "path": "corpus/sample.txt",
      "bytes": 42,
      "lines": 2,
      "tokens": 8,
      "words": 5,
      "punctuation": 3
    }
  ],
  "totals": {
    "bytes": 42,
    "lines": 2,
    "tokens": 8,
    "words": 5,
    "punctuation": 3
  }
}
```

The heuristic is byte based, so non-Latin scripts are grouped by UTF-8 byte runs rather than language-aware tokenizers. Binary files are read as text; point it at text corpora. Very long lines are handled by a 4 MiB scanner buffer. Lines above that limit return a scanner error; split them before counting.

## Tests

```sh
go test ./...
```
