package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertLinks(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "external link",
			in:   "See [Docker Engine API](https://docs.docker.com/engine/api/).",
			want: "See Docker Engine API (https://docs.docker.com/engine/api/).",
		},
		{
			name: "internal anchor",
			in:   "See [daemon configuration file](#daemon-configuration-file).",
			want: "See daemon configuration file.",
		},
		{
			name: "relative docs link",
			in:   "See [Storage](/engine/storage/).",
			want: "See Storage (https://docs.docker.com/engine/storage/).",
		},
		{
			name: "inline code preserved",
			in:   "Keep `[foo](https://example.com)` literal.",
			want: "Keep `[foo](https://example.com)` literal.",
		},
		{
			name: "multi-backtick inline code preserved",
			in:   "Keep ``[foo](https://example.com)`` literal.",
			want: "Keep ``[foo](https://example.com)`` literal.",
		},
		{
			name: "code inside link text",
			in:   "See [`docker` CLI](https://docs.docker.com/reference/cli/docker/) and [the `daemon.json` file](#daemon-configuration-file).",
			want: "See `docker` CLI (https://docs.docker.com/reference/cli/docker/) and the `daemon.json` file.",
		},
		{
			name: "balanced parentheses in URL",
			in:   "See [Docker](https://en.wikipedia.org/wiki/Docker_(software)#History).",
			want: "See Docker (https://en.wikipedia.org/wiki/Docker_(software)#History).",
		},
		{
			name: "markdown image untouched",
			in:   "Diagram: ![arch](https://example.com/a.png).",
			want: "Diagram: ![arch](https://example.com/a.png).",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := convertLinks(tc.in); got != tc.want {
				t.Fatalf("convertLinks(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTablesParsingAndFormatting(t *testing.T) {
	cells := splitTableRow(`| ` + "`mode`" + ` | ` + "`a|b`" + ` | desc with \| pipe |`)
	if len(cells) != 3 {
		t.Fatalf("expected 3 cells, got %d: %#v", len(cells), cells)
	}
	if cells[1] != "`a|b`" {
		t.Fatalf("unexpected cell[1]: %q", cells[1])
	}
	if cells[2] != "desc with | pipe" {
		t.Fatalf("unexpected cell[2]: %q", cells[2])
	}

	// GFM table without outer pipes and backticked first column should not double-bold.
	in := []string{
		"Key | Description",
		"--- | ---",
		"`FOO` | Value for foo",
	}
	got := strings.Join(convertTables(in), "\n")
	if !strings.Contains(got, "**FOO**\n: Value for foo") {
		t.Fatalf("unexpected table conversion:\n%s", got)
	}
	if strings.Contains(got, "**`FOO`**") {
		t.Fatalf("table term should not double-wrap backticks in bold:\n%s", got)
	}
}

func TestEdgeCases(t *testing.T) {
	// 1. Inline triple-backtick code at line start must not flip code block state.
	inFence := "```foo``` is inline code.\n\nSee [After](https://example.com)."
	gotFence := applyOutsideCodeBlocks(inFence, func(s string) string {
		return convertLinks(s)
	})
	if !strings.Contains(gotFence, "After (https://example.com)") {
		t.Fatalf("inline triple-backtick flipped fence state: %q", gotFence)
	}

	// 2. HTML comments inside inline code must be preserved.
	inComment := "Use `<!-- comment -->` in HTML.\n<!-- real\ncomment\n-->\nKeep."
	gotComment := stripHTMLComments(inComment)
	if !strings.Contains(gotComment, "`<!-- comment -->`") {
		t.Fatalf("inline code HTML comment stripped: %q", gotComment)
	}
	if strings.Contains(gotComment, "real") {
		t.Fatalf("multiline HTML comment not stripped: %q", gotComment)
	}

	// 3. Windows heading with {#id} must be filtered, and unrelated On Linux kept.
	winLines := []string{
		"## Section A",
		"### On Linux",
		"Keep standalone Linux heading.",
		"## Section B",
		"### On Linux",
		"Keep paired Linux body.",
		"### On Windows {#on-windows}",
		"Windows-only secret.",
	}
	filtered := strings.Join(filterWindowsSections(winLines), "\n")
	if strings.Contains(filtered, "Windows-only secret") {
		t.Fatalf("Windows heading with {#id} leaked:\n%s", filtered)
	}
	if strings.Count(filtered, "### On Linux") != 1 {
		t.Fatalf("expected standalone On Linux preserved and paired On Linux stripped:\n%s", filtered)
	}

	// 4. Code block inside GitHub alert must not convert links.
	alertLines := []string{
		"> [!NOTE]",
		"> Example:",
		"> ```markdown",
		"> [keep](https://example.com)",
		"> ```",
	}
	gotAlert := strings.Join(transformBody(alertLines), "\n")
	if !strings.Contains(gotAlert, "[keep](https://example.com)") {
		t.Fatalf("link inside alert code block was altered:\n%s", gotAlert)
	}

	// 5. Multiline link inside blockquote must not leak '>' into link text.
	mlQuote := "> [!NOTE]\n> See [the Docker\n> documentation](https://docs.docker.com/engine/)."
	gotQuote := collapseMultilineLinks(mlQuote)
	if strings.Contains(gotQuote, "> documentation") {
		t.Fatalf("blockquote marker leaked into collapsed link: %q", gotQuote)
	}

	// 6. Table immediately following paragraph must insert leading blank line.
	tblTight := []string{"Intro line:", "| Key | Val |", "| --- | --- |", "| `_k_` | Desc |"}
	gotTight := strings.Join(convertTables(tblTight), "\n")
	if !strings.Contains(gotTight, "Intro line:\n\n**\\_k\\_**\n: Desc") {
		t.Fatalf("tight table missing blank line or underscore escape:\n%s", gotTight)
	}

	// 7. Single-space long flag line must not be swallowed into previous flag.
	_, parsedFlags := parseUsageLines([]string{
		"Usage: dockerd [OPTIONS]",
		"Options:",
		"      --alpha string   First flag",
		"      --very-long-option-name-for-test string Single space description",
	})
	if len(parsedFlags) != 2 || parsedFlags[1].Long != "--very-long-option-name-for-test" {
		t.Fatalf("single-space long flag was not parsed: %#v", parsedFlags)
	}

	// 8. Headings must strip backticks to prevent troff \fR reset in .SS.
	gotHead := strings.Join(transformBody([]string{"### Default `ulimit` settings"}), "\n")
	if gotHead != "### Default ulimit settings" {
		t.Fatalf("heading backticks not stripped: %q", gotHead)
	}
}

func TestGenerateFromRealReference(t *testing.T) {
	refPath := filepath.Join("..", "..", "docs", "reference", "dockerd.md")
	data, err := os.ReadFile(refPath)
	if err != nil {
		t.Fatalf("read %s: %v", refPath, err)
	}

	out, err := generate(string(data))
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	// Required top-level sections and subsection level mapping.
	for _, want := range []string{
		`% "DOCKERD" "8"`,
		"# NAME",
		"# SYNOPSIS",
		"# DESCRIPTION",
		"# OPTIONS",
		"# EXAMPLES",
		"# SEE ALSO",
		"### Environment variables",
		"### Proxy configuration",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated manpage missing %q", want)
		}
	}

	// No ## headings should exist (go-md2man renders ## as top-level .SH).
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "## ") {
			t.Errorf("unexpected level-2 heading (would render as .SH): %q", line)
		}
	}

	// No double-bold **`...`** terms from tables.
	if strings.Contains(out, "**`") {
		t.Errorf("generated manpage contains nested bold+backtick syntax (**`)")
	}

	// Verify all 91 CLI flags are present in OPTIONS as definition list entries.
	summary, flags, _, _, err := extractUsageBlock(stripHTMLComments(stripFrontMatter(strings.ReplaceAll(string(data), "\r\n", "\n"))))
	if err != nil {
		t.Fatalf("extractUsageBlock: %v", err)
	}
	if summary == "" {
		t.Errorf("expected non-empty usage summary")
	}
	if len(flags) < 90 {
		t.Fatalf("expected at least 90 flags, got %d", len(flags))
	}
	for _, f := range flags {
		if !strings.Contains(out, "**"+f.Long+"**") {
			t.Errorf("generated manpage missing flag %s", f.Long)
		}
	}

	// Verify docs-site markup is stripped.
	for _, forbidden := range []string{
		"title: \"dockerd\"",
		"<!-- This file is maintained",
		"{#feature}",
		"{#log-format}",
		"{ .warning }",
		"[!NOTE]",
		"[!WARNING]",
	} {
		if strings.Contains(out, forbidden) {
			t.Errorf("generated manpage still contains docs-site markup %q", forbidden)
		}
	}

	// Verify links were converted cleanly.
	if strings.Contains(out, "](https://") || strings.Contains(out, "](#") {
		t.Errorf("generated manpage still contains unconverted Markdown link syntax")
	}
	if !strings.Contains(out, "default port associated with Docker metrics (https://github.com/prometheus/prometheus/wiki/Default-port-allocations)") {
		t.Errorf("multi-line Prometheus link was not converted as expected")
	}

	// Verify 3-column table descriptions (Default bridge network) are preserved.
	for _, desc := range []string{
		"Attach containers to a pre-existing bridge instead of `docker0`.",
		"IPv4 address of the bridge, in CIDR notation.",
		"Network MTU.",
	} {
		if !strings.Contains(out, desc) {
			t.Errorf("3-column table description missing: %q", desc)
		}
	}

	// Verify Windows-only content is stripped.
	for _, forbidden := range []string{
		"Windowsfilter",
		"windowsfilter",
		"Configure container isolation technology (Windows)",
		"On Windows",
		"# On Linux",
		"windows-dns-proxy",
		"named pipe",
		"Global\\docker-daemon-config",
		"hcsshim",
		"runhcs",
		"tcp://127.0.0.1:2376",
		"`30` seconds on Windows",
	} {
		if strings.Contains(out, forbidden) {
			t.Errorf("generated manpage still contains Windows-specific text %q", forbidden)
		}
	}
}
