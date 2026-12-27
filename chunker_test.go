package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleDoc = "# Backups\n\nNightly dumps land in /srv/backups.\n\n## Verify\n\nRun sqlite3 integrity_check.\n\n### Restore\n\nCopy the file back into place.\n"

func TestChunkMarkdownSplitsOnHeadings(t *testing.T) {
	chunks := ChunkMarkdown("docs/backups.md", sampleDoc, 1500)
	if len(chunks) != 3 {
		t.Fatalf("got %d chunks, want 3", len(chunks))
	}
	want := []struct {
		heading string
		level   int
	}{{"Backups", 1}, {"Verify", 2}, {"Restore", 3}}
	for i, w := range want {
		if chunks[i].Heading != w.heading || chunks[i].Level != w.level {
			t.Fatalf("chunk %d = %q/%d, want %q/%d", i, chunks[i].Heading, chunks[i].Level, w.heading, w.level)
		}
	}
	if chunks[0].Start != 0 {
		t.Fatalf("first chunk starts at %d, want 0", chunks[0].Start)
	}
}

func TestOffsetsMatchText(t *testing.T) {
	for _, c := range ChunkMarkdown("a.md", sampleDoc, 1500) {
		if got := sampleDoc[c.Start:c.End]; got != c.Text {
			t.Fatalf("offset slice %q does not match text %q", got, c.Text)
		}
	}
}

func TestPreambleBecomesOwnChunk(t *testing.T) {
	doc := "intro line\n\n# Title\n\nbody\n"
	chunks := ChunkMarkdown("p.md", doc, 1500)
	if len(chunks) != 2 {
		t.Fatalf("got %d chunks, want 2", len(chunks))
	}
	if chunks[0].Heading != "" || chunks[0].Level != 0 || chunks[0].Text != "intro line" {
		t.Fatalf("unexpected preamble chunk: %+v", chunks[0])
	}
}

func TestLongSectionIsSplit(t *testing.T) {
	doc := "# Notes\n\n" + strings.Repeat("keep this paragraph short.\n\n", 40)
	chunks := ChunkMarkdown("n.md", doc, 200)
	if len(chunks) < 2 {
		t.Fatalf("got %d chunks, want at least 2", len(chunks))
	}
	for _, c := range chunks {
		if len(c.Text) > 200 {
			t.Fatalf("chunk text is %d bytes, limit is 200", len(c.Text))
		}
	}
}

func TestHeadingLineRejectsNonHeadings(t *testing.T) {
	cases := []string{"", "#nospace", "####### too deep", "# "}
	for _, line := range cases {
		if _, _, ok := headingLine(line); ok {
			t.Fatalf("headingLine(%q) accepted a non-heading", line)
		}
	}
}

func TestRunWritesJSONL(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "backups.md"), []byte(sampleDoc), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "chunks.jsonl")
	var stdout, stderr bytes.Buffer
	if err := run([]string{"--out", out, "--quiet", dir}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3", len(lines))
	}
	var c Chunk
	if err := json.Unmarshal([]byte(lines[0]), &c); err != nil {
		t.Fatal(err)
	}
	if c.Path != filepath.Join(dir, "backups.md") {
		t.Fatalf("path = %q", c.Path)
	}
}
