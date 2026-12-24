package main

import (
	"strings"
	"unicode/utf8"
)

// Chunk is one JSONL record: a heading section or a fragment of one.
type Chunk struct {
	Path    string `json:"path"`
	Heading string `json:"heading"`
	Level   int    `json:"level"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
	Text    string `json:"text"`
}

type span struct {
	start int
	end   int
}

type heading struct {
	start int
	level int
	title string
}

// headingLine reports the level and title of an ATX heading line.
func headingLine(line string) (int, string, bool) {
	n := 0
	for n < len(line) && line[n] == '#' {
		n++
	}
	if n < 1 || n > 6 || n >= len(line) || line[n] != ' ' {
		return 0, "", false
	}
	title := strings.TrimSpace(line[n+1:])
	if title == "" {
		return 0, "", false
	}
	return n, title, true
}

// scanHeadings walks the document and records each heading byte offset.
func scanHeadings(content string) []heading {
	var heads []heading
	for offset := 0; offset < len(content); {
		line := content[offset:]
		if i := strings.IndexByte(line, '\n'); i >= 0 {
			line = line[:i]
		}
		if level, title, ok := headingLine(line); ok {
			heads = append(heads, heading{start: offset, level: level, title: title})
		}
		i := strings.IndexByte(content[offset:], '\n')
		if i < 0 {
			break
		}
		offset += i + 1
	}
	return heads
}

// splitSpan cuts [start,end) into pieces no longer than maxChars,
// preferring paragraph boundaries and never splitting a UTF-8 rune.
func splitSpan(content string, start, end, maxChars int) []span {
	var out []span
	pos := start
	for pos < end {
		if end-pos <= maxChars {
			out = append(out, span{start: pos, end: end})
			break
		}
		limit := pos + maxChars
		cut := strings.LastIndex(content[pos:limit], "\n\n")
		if cut > 0 {
			cut += pos + 2
		} else {
			cut = limit
			for cut > pos && !utf8.RuneStart(content[cut]) {
				cut--
			}
			if cut <= pos {
				cut = limit
			}
		}
		out = append(out, span{start: pos, end: cut})
		pos = cut
	}
	return out
}

// ChunkMarkdown splits content into chunks that follow heading boundaries.
func ChunkMarkdown(path, content string, maxChars int) []Chunk {
	if maxChars < 1 {
		maxChars = 1500
	}
	heads := scanHeadings(content)
	var out []Chunk
	emit := func(start, end, level int, title string) {
		for _, sp := range splitSpan(content, start, end, maxChars) {
			raw := content[sp.start:sp.end]
			text := strings.TrimSpace(raw)
			if text == "" {
				continue
			}
			off := sp.start + strings.Index(raw, text)
			out = append(out, Chunk{
				Path:    path,
				Heading: title,
				Level:   level,
				Start:   off,
				End:     off + len(text),
				Text:    text,
			})
		}
	}
	if len(heads) == 0 {
		emit(0, len(content), 0, "")
		return out
	}
	if heads[0].start > 0 {
		emit(0, heads[0].start, 0, "")
	}
	for i, h := range heads {
		end := len(content)
		if i+1 < len(heads) {
			end = heads[i+1].start
		}
		emit(h.start, end, h.level, h.title)
	}
	return out
}
