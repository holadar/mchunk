package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const defaultMaxChars = 1500

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "mchunk:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("mchunk", flag.ContinueOnError)
	fs.SetOutput(stderr)
	maxChars := fs.Int("max-chars", defaultMaxChars, "maximum chunk text length in bytes")
	outPath := fs.String("out", "-", "output file, - for stdout")
	quiet := fs.Bool("quiet", false, "suppress the summary line on stderr")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: mchunk [flags] <file-or-dir>...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *maxChars < 200 {
		return fmt.Errorf("max-chars must be at least 200, got %d", *maxChars)
	}
	paths, err := collect(fs.Args())
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no markdown files found")
	}
	out := stdout
	if *outPath != "-" {
		f, err := os.Create(*outPath)
		if err != nil {
			return err
		}
		defer f.Close()
		out = f
	}
	bw := bufio.NewWriter(out)
	enc := json.NewEncoder(bw)
	enc.SetEscapeHTML(false)
	total := 0
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		chunks := ChunkMarkdown(p, string(data), *maxChars)
		for _, c := range chunks {
			if err := enc.Encode(c); err != nil {
				return err
			}
		}
		total += len(chunks)
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	if !*quiet {
		fmt.Fprintf(stderr, "chunked %d files into %d chunks\n", len(paths), total)
	}
	return nil
}

// collect expands file and directory arguments into a sorted Markdown list.
func collect(args []string) ([]string, error) {
	seen := make(map[string]bool)
	var paths []string
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			add(filepath.Clean(arg))
			continue
		}
		err = filepath.WalkDir(arg, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if isMarkdown(p) {
				add(filepath.Clean(p))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func isMarkdown(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".markdown":
		return true
	}
	return false
}
