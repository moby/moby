package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

type cliFlag struct {
	Short       string
	Long        string
	Type        string
	Description string
}

type fenceState struct {
	active bool
	ch     byte
	length int
}

// update advances the CommonMark fenced code block state for line.
// It returns true if line itself is an opening or closing fence line.
func (f *fenceState) update(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	leadingSpaces := len(line) - len(trimmed)
	if leadingSpaces > 3 || len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return false
	}
	rest := trimmed[n:]
	if !f.active {
		// CommonMark: info string for backtick fences cannot contain backticks.
		if ch == '`' && strings.ContainsRune(rest, '`') {
			return false
		}
		f.active = true
		f.ch = ch
		f.length = n
		return true
	}
	// Closing fence: same char, length >= opening, only trailing whitespace.
	if ch == f.ch && n >= f.length && strings.TrimSpace(rest) == "" {
		f.active = false
		f.ch = 0
		f.length = 0
		return true
	}
	return false
}

var (
	reHeadingID       *regexp.Regexp
	reBlockAttr       *regexp.Regexp
	reAlertHeader     *regexp.Regexp
	reFlagLine        *regexp.Regexp
	reFlagLineSingle  *regexp.Regexp
	reMultilineLink   *regexp.Regexp
	reTableSep        *regexp.Regexp
	reWinGroupPipe    *regexp.Regexp
	reWinClientTCP    *regexp.Regexp
	reWinStorageOnly  *regexp.Regexp
	reWinStopTimeout  *regexp.Regexp
	reWinReloadGlobal *regexp.Regexp
)

// compileRegex compiles static patterns without regexp.MustCompile to stay
// compliant with the repo's forbidigo rule (man is a separate Go module and
// cannot import daemon/internal/lazyregexp).
func compileRegex(pattern string) *regexp.Regexp {
	r, err := regexp.Compile(pattern)
	if err != nil {
		panic(fmt.Sprintf("invalid regexp %q: %v", pattern, err))
	}
	return r
}

func init() {
	reHeadingID = compileRegex(`\s*\{#[^}]+\}\s*$`)
	reBlockAttr = compileRegex(`^\s*\{\s*\.[a-zA-Z0-9_-]+\s*\}\s*$`)
	reAlertHeader = compileRegex(`^>\s*\[!(NOTE|WARNING|TIP|IMPORTANT|CAUTION)\]\s*$`)
	reFlagLine = compileRegex(`^(?:\s+(-[a-zA-Z0-9]),\s+|\s+)(--[a-zA-Z0-9][a-zA-Z0-9-]*)(?:\s+([a-zA-Z0-9_-]+))?\s{2,}(.+)$`)
	reFlagLineSingle = compileRegex(`^(?:\s+(-[a-zA-Z0-9]),\s+|\s+)(--[a-zA-Z0-9][a-zA-Z0-9-]*)(?:\s+([a-zA-Z0-9_-]+))?\s+(.+)$`)
	reMultilineLink = compileRegex(`\[([^\[\]\n]+\n[^\[\]]+)\]\(([^)\s]+)\)`)
	reTableSep = compileRegex(`^\|?(\s*:?-+:?\s*\|)+\s*:?-+:?\s*\|?$`)

	reWinGroupPipe = compileRegex(`\s*On Windows,\s+` + "`--group`" + `\s+sets the users or groups that\s+can access the named pipe\.`)
	reWinClientTCP = compileRegex(`,\s+and\s+` + "`tcp://127\\.0\\.0\\.1:2376`" + `\s+on Windows`)
	reWinStorageOnly = compileRegex(`(?m)^On Windows,\s+the Docker daemon only supports the\s+` + "`windowsfilter`" + `\s+storage driver\.\s*\n?`)
	reWinStopTimeout = compileRegex(`\s+and\s+` + "`30`" + `\s+seconds on Windows`)
	reWinReloadGlobal = compileRegex(`,\s+and a global event in Windows with the key\s+` + "`Global\\\\docker-daemon-config-\\$PID`")
}

func main() {
	inPath := flag.String("in", "", "path to input markdown reference file")
	outPath := flag.String("out", "", "path to output manpage markdown file")
	flag.Parse()

	var (
		data []byte
		err  error
	)
	if *inPath == "" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*inPath)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen-manpage: read input: %v\n", err)
		os.Exit(1)
	}

	out, err := generate(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen-manpage: %v\n", err)
		os.Exit(1)
	}

	if *outPath == "" {
		_, err = io.WriteString(os.Stdout, out)
	} else {
		err = os.WriteFile(*outPath, []byte(out), 0o644)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "gen-manpage: write output: %v\n", err)
		os.Exit(1)
	}
}

func generate(src string) (string, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = stripFrontMatter(src)
	src = stripHTMLComments(src)

	summary, flags, optionsNote, body, err := extractUsageBlock(src)
	if err != nil {
		return "", err
	}
	if len(flags) == 0 {
		return "", errors.New("no CLI options found in usage block")
	}

	bodyLines := filterWindowsSections(strings.Split(body, "\n"))
	body = strings.Join(bodyLines, "\n")
	body = applyOutsideCodeBlocks(body, func(seg string) string {
		seg = stripWindowsPhrases(seg)
		seg = collapseMultilineLinks(seg)
		return seg
	})

	bodyLines = strings.Split(body, "\n")
	bodyLines = convertTables(bodyLines)
	transformedLines := transformBody(bodyLines)

	descSection, restSections := splitDescriptionSection(transformedLines)

	var b strings.Builder
	b.WriteString("% \"DOCKERD\" \"8\" \"Docker\" \"Docker Community\" \"Docker User Manuals\"\n\n")
	b.WriteString("# NAME\n\n")
	if summary == "" {
		summary = "Enable daemon mode"
	}
	b.WriteString("dockerd - " + summary + "\n\n")

	b.WriteString("# SYNOPSIS\n\n")
	b.WriteString(formatSynopsis(flags))
	b.WriteString("\n\n")

	if len(descSection) > 0 {
		b.WriteString(strings.TrimSpace(strings.Join(descSection, "\n")))
		b.WriteString("\n\n")
	}

	b.WriteString("# OPTIONS\n\n")
	b.WriteString(formatOptions(flags, optionsNote))
	b.WriteString("\n\n")

	if len(restSections) > 0 {
		b.WriteString(strings.TrimSpace(strings.Join(restSections, "\n")))
		b.WriteString("\n\n")
	}

	b.WriteString("# SEE ALSO\n\n")
	b.WriteString("**docker**(1)\n")

	return collapseBlankLines(b.String()), nil
}

func stripFrontMatter(src string) string {
	if !strings.HasPrefix(src, "---\n") {
		return src
	}
	rest := src[4:]
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		if strings.HasSuffix(rest, "\n---") {
			return ""
		}
		return src
	}
	return rest[idx+5:]
}

// matchCodeSpan checks if s[i:] starts a CommonMark inline code span and
// returns the index immediately after its closing backtick delimiter, or -1.
func matchCodeSpan(s string, i int) int {
	if i >= len(s) || s[i] != '`' {
		return -1
	}
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	j := i + n
	for j < len(s) {
		if s[j] == '`' {
			m := 0
			for j+m < len(s) && s[j+m] == '`' {
				m++
			}
			if m == n {
				return j + m
			}
			j += m
			continue
		}
		j++
	}
	return -1
}

func stripHTMLComments(src string) string {
	lines := strings.Split(src, "\n")
	out := make([]string, 0, len(lines))
	var fence fenceState
	inComment := false

	for _, line := range lines {
		if !inComment {
			if fence.update(line) {
				out = append(out, line)
				continue
			}
		}
		if fence.active {
			out = append(out, line)
			continue
		}

		hadComment := inComment
		var b strings.Builder
		i := 0
		for i < len(line) {
			if inComment {
				end := strings.Index(line[i:], "-->")
				if end < 0 {
					i = len(line)
					break
				}
				i += end + 3
				inComment = false
				continue
			}
			if line[i] == '`' {
				if end := matchCodeSpan(line, i); end > 0 {
					b.WriteString(line[i:end])
					i = end
					continue
				}
			}
			if strings.HasPrefix(line[i:], "<!--") {
				hadComment = true
				inComment = true
				i += 4
				continue
			}
			b.WriteByte(line[i])
			i++
		}
		cur := b.String()
		if hadComment && strings.TrimSpace(cur) == "" {
			continue
		}
		out = append(out, cur)
	}
	return strings.Join(out, "\n")
}

func extractUsageBlock(src string) (string, []cliFlag, string, string, error) {
	lines := strings.Split(src, "\n")
	startFence := -1
	endFence := -1
	var fence fenceState
	for i, line := range lines {
		wasActive := fence.active
		if fence.update(line) {
			if !wasActive && startFence < 0 {
				if i+1 < len(lines) && strings.Contains(lines[i+1], "Usage:") && strings.Contains(lines[i+1], "dockerd") {
					startFence = i
				}
			} else if wasActive && startFence >= 0 && !fence.active {
				endFence = i
				break
			}
		}
	}
	if startFence < 0 || endFence < 0 {
		return "", nil, "", "", errors.New("could not locate dockerd usage block")
	}

	usageLines := lines[startFence+1 : endFence]
	summary, flags := parseUsageLines(usageLines)

	restIdx := endFence + 1
	optionsNote := ""
	for restIdx < len(lines) {
		trimmed := strings.TrimSpace(lines[restIdx])
		if trimmed == "" {
			restIdx++
			continue
		}
		if strings.HasPrefix(trimmed, "Options with []") {
			optionsNote = trimmed
			restIdx++
			continue
		}
		break
	}

	body := strings.Join(lines[restIdx:], "\n")
	return summary, flags, optionsNote, body, nil
}

func parseUsageLines(lines []string) (string, []cliFlag) {
	var summary string
	var flags []cliFlag
	inOptions := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inOptions {
			if trimmed == "" || strings.HasPrefix(trimmed, "Usage:") {
				continue
			}
			if trimmed == "Options:" {
				inOptions = true
				continue
			}
			if summary == "" {
				summary = strings.TrimSuffix(trimmed, ".")
			}
			continue
		}

		if trimmed == "" {
			continue
		}
		if m := reFlagLine.FindStringSubmatch(line); m != nil {
			flags = append(flags, cliFlag{
				Short:       m[1],
				Long:        m[2],
				Type:        m[3],
				Description: strings.TrimSpace(m[4]),
			})
		} else if m := reFlagLineSingle.FindStringSubmatch(line); m != nil {
			flags = append(flags, cliFlag{
				Short:       m[1],
				Long:        m[2],
				Type:        m[3],
				Description: strings.TrimSpace(m[4]),
			})
		} else if len(flags) > 0 && strings.HasPrefix(line, " ") {
			flags[len(flags)-1].Description += " " + trimmed
		}
	}
	return summary, flags
}

func headingLevel(line string) (int, string) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return 0, ""
	}
	level := 0
	for level < len(trimmed) && trimmed[level] == '#' {
		level++
	}
	if level >= len(trimmed) || trimmed[level] != ' ' {
		return 0, ""
	}
	return level, strings.TrimSpace(trimmed[level+1:])
}

func cleanHeadingTitle(title string) string {
	return strings.TrimSpace(reHeadingID.ReplaceAllString(title, ""))
}

func isWindowsOnlyHeading(title string) bool {
	lower := strings.ToLower(cleanHeadingTitle(title))
	if strings.Contains(lower, "windowsfilter") {
		return true
	}
	if strings.Contains(lower, "(windows)") {
		return true
	}
	if lower == "on windows" {
		return true
	}
	return false
}

// hasSiblingOnWindows checks whether there is a sibling "On Windows" heading
// at the same level within the same parent section.
func hasSiblingOnWindows(lines []string, idx, targetLevel int) bool {
	var f fenceState
	for i := idx + 1; i < len(lines); i++ {
		if f.update(lines[i]) || f.active {
			continue
		}
		lvl, title := headingLevel(lines[i])
		if lvl == 0 {
			continue
		}
		if lvl < targetLevel {
			return false
		}
		if lvl == targetLevel && strings.EqualFold(cleanHeadingTitle(title), "On Windows") {
			return true
		}
	}
	return false
}

func filterWindowsSections(lines []string) []string {
	out := make([]string, 0, len(lines))
	var fence fenceState
	skipHeadingLevel := 0
	skipWindowsBullet := false

	for idx, line := range lines {
		if fence.update(line) || fence.active {
			if skipHeadingLevel == 0 && !skipWindowsBullet {
				out = append(out, line)
			}
			continue
		}

		if lvl, title := headingLevel(line); lvl > 0 {
			skipWindowsBullet = false
			if skipHeadingLevel > 0 && lvl <= skipHeadingLevel {
				skipHeadingLevel = 0
			}
			if skipHeadingLevel > 0 {
				continue
			}
			if isWindowsOnlyHeading(title) {
				skipHeadingLevel = lvl
				continue
			}
			if strings.EqualFold(cleanHeadingTitle(title), "On Linux") && hasSiblingOnWindows(lines, idx, lvl) {
				// Strip the orphaned "On Linux" subheading while keeping its body content.
				continue
			}
			out = append(out, line)
			continue
		}

		if skipHeadingLevel > 0 {
			continue
		}

		if skipWindowsBullet {
			if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") {
				continue
			}
			skipWindowsBullet = false
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
		}

		if strings.HasPrefix(strings.TrimSpace(line), "- `windows-dns-proxy`") {
			skipWindowsBullet = true
			continue
		}

		out = append(out, line)
	}
	return out
}

func applyOutsideCodeBlocks(src string, fn func(string) string) string {
	lines := strings.Split(src, "\n")
	var result []string
	var buf []string
	var fence fenceState

	flush := func() {
		if len(buf) == 0 {
			return
		}
		transformed := fn(strings.Join(buf, "\n"))
		result = append(result, strings.Split(transformed, "\n")...)
		buf = nil
	}

	for _, line := range lines {
		wasActive := fence.active
		if fence.update(line) {
			if !wasActive {
				flush()
			}
			result = append(result, line)
			continue
		}
		if fence.active {
			result = append(result, line)
		} else {
			buf = append(buf, line)
		}
	}
	flush()
	return strings.Join(result, "\n")
}

func stripWindowsPhrases(seg string) string {
	seg = reWinGroupPipe.ReplaceAllString(seg, "")
	seg = reWinClientTCP.ReplaceAllString(seg, "")
	seg = reWinStorageOnly.ReplaceAllString(seg, "")
	seg = reWinStopTimeout.ReplaceAllString(seg, "")
	seg = reWinReloadGlobal.ReplaceAllString(seg, "")
	return seg
}

func collapseMultilineLinks(seg string) string {
	return reMultilineLink.ReplaceAllStringFunc(seg, func(match string) string {
		m := reMultilineLink.FindStringSubmatch(match)
		if m == nil {
			return match
		}
		rawLines := strings.Split(m[1], "\n")
		for i := 1; i < len(rawLines); i++ {
			rawLines[i] = strings.TrimLeft(strings.TrimSpace(rawLines[i]), ">")
		}
		text := strings.Join(strings.Fields(strings.Join(rawLines, " ")), " ")
		return "[" + text + "](" + m[2] + ")"
	})
}

func splitTableRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "|") {
		trimmed = trimmed[1:]
	}
	if strings.HasSuffix(trimmed, "|") && !strings.HasSuffix(trimmed, `\|`) {
		trimmed = trimmed[:len(trimmed)-1]
	}

	var cells []string
	var cur strings.Builder
	escaped := false
	i := 0
	for i < len(trimmed) {
		ch := trimmed[i]
		if escaped {
			if ch == '|' {
				cur.WriteByte('|')
			} else {
				cur.WriteByte('\\')
				cur.WriteByte(ch)
			}
			escaped = false
			i++
			continue
		}
		if ch == '`' {
			if end := matchCodeSpan(trimmed, i); end > 0 {
				cur.WriteString(trimmed[i:end])
				i = end
				continue
			}
		}
		if ch == '\\' {
			escaped = true
			i++
			continue
		}
		if ch == '|' {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
			continue
		}
		cur.WriteByte(ch)
		i++
	}
	if escaped {
		cur.WriteByte('\\')
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

func isTableRow(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed != "" && strings.Contains(trimmed, "|")
}

// formatBoldTerm formats a table key in bold without nesting backtick code
// inside **...** (which causes go-md2man to emit nested \fB\fB...\fR\fP and
// leak bold font state in troff).
func formatBoldTerm(s string) string {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) >= 2 && trimmed[0] == '`' && trimmed[len(trimmed)-1] == '`' && !strings.Contains(trimmed[1:len(trimmed)-1], "`") {
		inner := strings.ReplaceAll(trimmed[1:len(trimmed)-1], "_", "\\_")
		inner = strings.ReplaceAll(inner, "*", "\\*")
		return "**" + inner + "**"
	}
	if strings.HasPrefix(trimmed, "**") && strings.HasSuffix(trimmed, "**") {
		return trimmed
	}
	if strings.Contains(trimmed, "`") {
		return trimmed
	}
	return "**" + trimmed + "**"
}

func convertTables(lines []string) []string {
	out := make([]string, 0, len(lines))
	var fence fenceState

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if fence.update(line) || fence.active {
			out = append(out, line)
			continue
		}

		if isTableRow(line) && i+1 < len(lines) && reTableSep.MatchString(strings.TrimSpace(lines[i+1])) {
			if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "")
			}
			i += 2
			for i < len(lines) && isTableRow(lines[i]) {
				cells := splitTableRow(lines[i])
				switch len(cells) {
				case 0:
				case 1:
					out = append(out, cells[0], "")
				case 2:
					out = append(out, formatBoldTerm(cells[0]), ": "+cells[1], "")
				default:
					rest := strings.Join(cells[2:], " ")
					term := formatBoldTerm(cells[0])
					if cells[1] != "" {
						term += " (" + cells[1] + ")"
					}
					out = append(out, term, ": "+rest, "")
				}
				i++
			}
			i--
			continue
		}

		out = append(out, line)
	}
	return out
}

// parseMarkdownLink attempts to parse [text](url) starting at line[start] == '['.
// It supports inline code spans inside text and balanced parentheses in url.
func parseMarkdownLink(line string, start int) (text, target string, end int, ok bool) {
	if start >= len(line) || line[start] != '[' {
		return "", "", 0, false
	}
	i := start + 1
	for i < len(line) && line[i] != ']' {
		if line[i] == '`' {
			if ce := matchCodeSpan(line, i); ce > 0 {
				i = ce
				continue
			}
		}
		if line[i] == '[' {
			return "", "", 0, false
		}
		i++
	}
	if i >= len(line) || line[i] != ']' || i+1 >= len(line) || line[i+1] != '(' {
		return "", "", 0, false
	}
	text = strings.TrimSpace(line[start+1 : i])
	j := i + 2
	depth := 1
	for j < len(line) && depth > 0 {
		ch := line[j]
		if ch == ' ' || ch == '\t' || ch == '\n' {
			return "", "", 0, false
		}
		if ch == '(' {
			depth++
		} else if ch == ')' {
			depth--
			if depth == 0 {
				target = strings.TrimSpace(line[i+2 : j])
				if text == "" || target == "" {
					return "", "", 0, false
				}
				return text, target, j + 1, true
			}
		}
		j++
	}
	return "", "", 0, false
}

func convertLinks(line string) string {
	var b strings.Builder
	i := 0
	for i < len(line) {
		if line[i] == '`' {
			if end := matchCodeSpan(line, i); end > 0 {
				b.WriteString(line[i:end])
				i = end
				continue
			}
		}
		// Leave Markdown image syntax ![alt](url) untouched.
		if line[i] == '!' && i+1 < len(line) && line[i+1] == '[' {
			if _, _, end, ok := parseMarkdownLink(line, i+1); ok {
				b.WriteString(line[i:end])
				i = end
				continue
			}
		}
		if line[i] == '[' {
			if text, target, end, ok := parseMarkdownLink(line, i); ok {
				if strings.HasPrefix(target, "#") {
					b.WriteString(text)
				} else {
					if strings.HasPrefix(target, "/") {
						target = "https://docs.docker.com" + target
					}
					if text == target {
						b.WriteString(target)
					} else {
						b.WriteString(text + " (" + target + ")")
					}
				}
				i = end
				continue
			}
		}
		b.WriteByte(line[i])
		i++
	}
	return b.String()
}

func transformBody(lines []string) []string {
	out := make([]string, 0, len(lines))
	var fence fenceState
	inAlert := false
	alertKind := ""
	var alertFence fenceState
	var alertBuf []string

	flushAlert := func() {
		if !inAlert {
			return
		}
		label := strings.ToUpper(alertKind[:1]) + strings.ToLower(alertKind[1:])
		if len(alertBuf) > 0 {
			first := strings.TrimSpace(alertBuf[0])
			if strings.HasPrefix(first, "```") || strings.HasPrefix(first, "~~~") || strings.HasPrefix(first, "- ") || strings.HasPrefix(first, "* ") {
				out = append(out, "**"+label+":**", "")
				out = append(out, alertBuf...)
			} else {
				alertBuf[0] = "**" + label + ":** " + alertBuf[0]
				out = append(out, alertBuf...)
			}
		}
		inAlert = false
		alertKind = ""
		alertFence = fenceState{}
		alertBuf = nil
	}

	for _, line := range lines {
		if fence.update(line) || fence.active {
			flushAlert()
			out = append(out, line)
			continue
		}

		if reBlockAttr.MatchString(line) {
			flushAlert()
			continue
		}

		trimmed := strings.TrimSpace(line)
		if m := reAlertHeader.FindStringSubmatch(trimmed); m != nil {
			flushAlert()
			inAlert = true
			alertKind = m[1]
			continue
		}

		if inAlert {
			if strings.HasPrefix(trimmed, ">") {
				raw := strings.TrimPrefix(trimmed, ">")
				if strings.HasPrefix(raw, " ") {
					raw = raw[1:]
				}
				if alertFence.update(raw) || alertFence.active {
					alertBuf = append(alertBuf, raw)
				} else if strings.TrimSpace(raw) != "" {
					alertBuf = append(alertBuf, convertLinks(strings.TrimRight(raw, " \t")))
				} else if len(alertBuf) > 0 {
					alertBuf = append(alertBuf, "")
				}
				continue
			}
			flushAlert()
		}

		if lvl, title := headingLevel(line); lvl > 0 {
			title = cleanHeadingTitle(title)
			title = convertLinks(title)
			title = strings.ReplaceAll(title, "`", "")
			// go-md2man maps both # and ## to .SH (top-level section) and ###+ to .SS (subsection).
			// Promote original ## (Description, Examples) to # (.SH) and keep ###+ at ### (.SS).
			if lvl <= 2 {
				out = append(out, "# "+strings.ToUpper(title))
			} else {
				out = append(out, "### "+title)
			}
			continue
		}

		out = append(out, convertLinks(line))
	}
	flushAlert()
	return out
}

func splitDescriptionSection(lines []string) ([]string, []string) {
	descStart := -1
	for i, line := range lines {
		if lvl, title := headingLevel(line); lvl == 1 && strings.EqualFold(title, "DESCRIPTION") {
			descStart = i
			break
		}
	}
	if descStart < 0 {
		return nil, lines
	}
	descEnd := len(lines)
	for i := descStart + 1; i < len(lines); i++ {
		if lvl, _ := headingLevel(lines[i]); lvl == 1 {
			descEnd = i
			break
		}
	}
	desc := lines[descStart:descEnd]
	rest := append([]string{}, lines[:descStart]...)
	rest = append(rest, lines[descEnd:]...)
	return desc, rest
}

func formatSynopsis(flags []cliFlag) string {
	var parts []string
	parts = append(parts, "**dockerd**")
	for _, f := range flags {
		var name string
		if f.Short != "" {
			name = "**" + f.Short + "**|**" + f.Long + "**"
		} else {
			name = "**" + f.Long + "**"
		}
		if f.Type != "" {
			name += "[=*" + f.Type + "*]"
		}
		parts = append(parts, "["+name+"]")
	}
	return strings.Join(parts, "\n")
}

func formatOptions(flags []cliFlag, note string) string {
	var lines []string
	if note != "" {
		lines = append(lines, note, "")
	}
	for _, f := range flags {
		var header string
		if f.Short != "" {
			header = "**" + f.Short + "**, **" + f.Long + "**"
		} else {
			header = "**" + f.Long + "**"
		}
		if f.Type != "" {
			header += "=*" + f.Type + "*"
		}
		lines = append(lines, header, ": "+f.Description, "")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func collapseBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	blankCount := 0
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			blankCount++
			if blankCount <= 1 {
				out = append(out, "")
			}
		} else {
			blankCount = 0
			out = append(out, l)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n")) + "\n"
}
