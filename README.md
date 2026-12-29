# mchunk

Split Markdown documents into heading-aligned chunks and print one JSON object per line, with byte offsets into the source file.

## Quick start

```sh
go run . docs/ --max-chars 1500 > chunks.jsonl
```

Clone it if you prefer a local build:

```sh
git clone https://github.com/holadar/mchunk
cd mchunk
go build -o mchunk .
```

Each line is a self-contained record:

```json
{"path":"docs/backups.md","heading":"Verify a backup","level":2,"start":412,"end":690,"text":"## Verify a backup\n\nRun sqlite3 ..."}
```

## How it works

- The walker collects `.md` and `.markdown` files from every argument and sorts them.
- A line counts as a heading when it starts with one to six `#` characters followed by a space.
- A section runs from its heading to the next heading of any level; text before the first heading becomes a preamble chunk with an empty heading.
- Sections longer than `--max-chars` are cut at blank-line boundaries, falling back to a rune-safe hard cut.
- Every record carries byte offsets, so downstream code can slice the original file instead of trusting the copy.

## Options

| flag | default | meaning |
| --- | --- | --- |
| `--max-chars` | `1500` | maximum chunk text length in bytes, minimum 200 |
| `--out` | `-` | write JSONL to a file instead of stdout |
| `--quiet` | `false` | skip the summary line on stderr |

Exit status is 0 on success and 1 on any walk, read, or write error; invalid flags exit with 2.

## Output format

- `path` - file the chunk came from, cleaned and relative to the working directory
- `heading` - heading title, empty for preamble text
- `level` - heading depth 1..6, 0 for preamble text
- `start` / `end` - byte offsets into the original file
- `text` - trimmed chunk text

Offsets always satisfy `source[start:end] == text`.

## Project layout

```text
main.go          flags, file walking, JSONL writer
chunker.go       heading scan and section splitting
chunker_test.go  unit tests for parsing, offsets, and splitting
```

## Development

```sh
go vet ./...
go test ./...
```

## Limitations

- Setext headings (`===` underlines) are not detected.
- Fenced code blocks are not parsed, so a `#` line inside a fence still counts as a heading.
- Offsets are byte based, not rune or line based.

## License

MIT. See LICENSE.
