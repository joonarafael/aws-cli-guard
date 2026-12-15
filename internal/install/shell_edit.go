package install

import (
	"errors"
	"strings"
)

const (
	shellMarkerBegin = "# aws-cli-guard begin"
	shellMarkerEnd   = "# aws-cli-guard end"
)

// ErrShellMarkersConflict is returned when startup marker comments are malformed.
var ErrShellMarkersConflict = errors.New("aws-cli-guard: shell startup markers conflict")

// ErrShellUnsupportedLineEndings is returned when the startup file contains carriage returns.
var ErrShellUnsupportedLineEndings = errors.New(
	"aws-cli-guard: shell startup file has unsupported line endings",
)

func shellBlockLines(prefix string) []string {
	const shellBlockHeadTail = 2

	inner := make([]string, 0, shellBlockHeadTail+len(shellCompletionInnerLines(prefix)))
	inner = append(inner, shellMarkerBegin)
	inner = append(inner, shellPathExport(prefix))
	inner = append(inner, shellCompletionInnerLines(prefix)...)
	inner = append(inner, shellMarkerEnd)

	return inner
}

// shellPathExport quotes prefix so spaces and $ stay literal. "$PATH" stays
// double-quoted so the shell expands the existing path when it starts.
func shellPathExport(prefix string) string {
	return "export PATH=" + shellSingleQuote(prefix) + `:"$PATH"`
}

// shellPathExportLegacy is the pre-F-21 export line uninstall may remove.
func shellPathExportLegacy(prefix string) string {
	return "export PATH=" + shellSingleQuote(prefix+":$PATH")
}

func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func shellBlock(prefix string) string {
	return strings.Join(shellBlockLines(prefix), "\n")
}

func markerPositions(content string) (int, int, error) {
	if strings.Contains(content, "\r") {
		return 0, 0, ErrShellUnsupportedLineEndings
	}

	lines := strings.Split(content, "\n")

	var begins, ends []int

	for lineIdx, line := range lines {
		switch line {
		case shellMarkerBegin:
			begins = append(begins, lineIdx)
		case shellMarkerEnd:
			ends = append(ends, lineIdx)
		}
	}

	if len(begins) > 1 || len(ends) > 1 {
		return 0, 0, ErrShellMarkersConflict
	}

	if len(begins) != len(ends) {
		return 0, 0, ErrShellMarkersConflict
	}

	if len(begins) == 0 {
		return -1, -1, nil
	}

	if begins[0] >= ends[0] {
		return 0, 0, ErrShellMarkersConflict
	}

	return begins[0], ends[0], nil
}

func editShellStartup(content string, prefix string, remove bool) (string, bool, error) {
	beginAt, endAt, err := markerPositions(content)
	if err != nil {
		return "", false, err
	}

	if remove {
		if beginAt < 0 {
			return content, false, nil
		}

		lines := strings.Split(content, "\n")
		head := lines[:beginAt]
		tail := lines[endAt+1:]
		updated := make([]string, 0, len(head)+len(tail))
		updated = append(updated, head...)
		updated = append(updated, tail...)

		out := joinStartupLines(updated)

		return out, out != content, nil
	}

	block := shellBlock(prefix)

	if beginAt < 0 {
		return appendShellBlock(content, block)
	}

	lines := strings.Split(content, "\n")

	existing := strings.Join(lines[beginAt:endAt+1], "\n")
	if existing == block {
		return content, false, nil
	}

	head := lines[:beginAt]
	tail := lines[endAt+1:]
	blockLines := shellBlockLines(prefix)
	replaced := make([]string, 0, len(head)+len(blockLines)+len(tail))
	replaced = append(replaced, head...)
	replaced = append(replaced, blockLines...)
	replaced = append(replaced, tail...)

	return joinStartupLines(replaced), true, nil
}

func appendShellBlock(content, block string) (string, bool, error) {
	if content == "" {
		return block + "\n", true, nil
	}

	prefix := content
	if !strings.HasSuffix(prefix, "\n") {
		prefix += "\n"
	}

	next := prefix + block + "\n"

	return next, true, nil
}

func shellExportLineMatchesPrefix(line, prefix string) bool {
	return line == shellPathExport(prefix) || line == shellPathExportLegacy(prefix)
}

func parseShellExportPrefix(line string) (string, bool) {
	const head = "export PATH="
	if !strings.HasPrefix(line, head) {
		return "", false
	}

	rest := line[len(head):]

	const modernSuffix = `:"$PATH"`
	if strings.HasSuffix(rest, modernSuffix) {
		body := rest[:len(rest)-len(modernSuffix)]

		prefix, ok := unquoteShellSingleQuoted(body)
		if !ok {
			return "", false
		}

		return prefix, true
	}

	if len(rest) < 2 || rest[0] != '\'' || rest[len(rest)-1] != '\'' {
		return "", false
	}

	inner, ok := unquoteShellSingleQuoted(rest)
	if !ok || !strings.HasSuffix(inner, ":$PATH") {
		return "", false
	}

	return strings.TrimSuffix(inner, ":$PATH"), true
}

func unquoteShellSingleQuoted(quoted string) (string, bool) {
	if len(quoted) < 2 || quoted[0] != '\'' || quoted[len(quoted)-1] != '\'' {
		return "", false
	}

	body := quoted[1 : len(quoted)-1]

	var out strings.Builder

	for idx := 0; idx < len(body); idx++ {
		if body[idx] != '\'' {
			out.WriteByte(body[idx])

			continue
		}

		if idx+1 >= len(body) || body[idx+1] != '\'' {
			return "", false
		}

		out.WriteByte('\'')

		idx++
	}

	return out.String(), true
}

func editShellStartupUninstall(content, prefix string) (string, bool, error) {
	beginAt, endAt, err := markerPositions(content)
	if err != nil {
		return "", false, err
	}

	if beginAt < 0 {
		return content, false, nil
	}

	lines := strings.Split(content, "\n")

	inner := lines[beginAt+1 : endAt]
	if len(inner) == 0 {
		return "", false, ErrShellBlockUnrecognized
	}

	if !shellBlockInnerRecognized(inner, prefix) {
		if len(inner) > 0 && shellExportLineMatchesPrefix(inner[0], prefix) {
			return "", false, ErrShellBlockUnrecognized
		}

		exported, ok := parseShellExportPrefix(inner[0])
		if !ok {
			return "", false, ErrShellBlockUnrecognized
		}

		if exported != prefix {
			return content, false, nil
		}

		return "", false, ErrShellBlockUnrecognized
	}

	return editShellStartup(content, prefix, true)
}

func shellBlockInnerRecognized(inner []string, prefix string) bool {
	if len(inner) == 0 {
		return false
	}

	if !shellExportLineMatchesPrefix(inner[0], prefix) {
		return false
	}

	rest := inner[1:]
	if len(rest) == 0 {
		return true
	}

	want := shellCompletionInnerLines(prefix)

	if len(rest) != len(want) {
		return false
	}

	for i := range want {
		if rest[i] != want[i] {
			return false
		}
	}

	return true
}

func joinStartupLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}

	out := strings.Join(lines, "\n")
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}

	return out
}
