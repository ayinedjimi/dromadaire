//go:build windows || darwin

package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true,
	"COM5": true, "COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true,
	"LPT5": true, "LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

var illegalChars = regexp.MustCompile(`[<>:"/\\|?*&^%\x00-\x1f]`)
var reOrderedItem = regexp.MustCompile(`^(\d+)\.\s+(.*)$`)

func sanitizeFilename(name, requiredExt string) string {
	name = filepath.Base(name)
	name = illegalChars.ReplaceAllString(name, "_")
	name = strings.TrimRight(name, ". ")

	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	if stem == "" {
		stem = "document"
	}
	if reservedNames[strings.ToUpper(stem)] {
		stem = stem + "_file"
	}
	if !utf8.ValidString(stem) {
		stem = "document"
	}
	if utf8.RuneCountInString(stem) > 100 {
		runes := []rune(stem)
		stem = string(runes[:100])
	}

	if !strings.EqualFold(ext, requiredExt) {
		ext = requiredExt
	}
	return stem + ext
}

func ResolveOutputDirFor(workingDir string) (string, error) {
	return resolveOutputDir(workingDir)
}

func resolveOutputDir(workingDir string) (string, error) {
	if workingDir != "" {
		exeDir := filepath.Dir(workingDir)
		marker := filepath.Join(exeDir, "portable.marker")
		if _, err := os.Stat(marker); err == nil {
			dir := filepath.Join(exeDir, "data", "documents")
			return dir, os.MkdirAll(dir, 0o755)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot find home directory: %w", err)
	}
	dir := filepath.Join(home, "Documents", "Dromadaire")
	return dir, os.MkdirAll(dir, 0o755)
}

func uniquePath(dir, filename string) string {
	full := filepath.Join(dir, filename)
	if _, err := os.Stat(full); os.IsNotExist(err) {
		return full
	}
	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)
	for i := 2; i < 1000; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", stem, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return full
}

type mdBlock struct {
	kind  string // "h1","h2","h3","p","ul","ol","table"
	text  string
	items []string     // for lists
	rows  [][]string   // for tables
}

func parseSimpleMarkdown(text string) []mdBlock {
	var blocks []mdBlock
	lines := strings.Split(text, "\n")
	var currentList *mdBlock
	var currentTable *mdBlock

	flushList := func() {
		if currentList != nil {
			blocks = append(blocks, *currentList)
			currentList = nil
		}
	}
	flushTable := func() {
		if currentTable != nil {
			blocks = append(blocks, *currentTable)
			currentTable = nil
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.Contains(trimmed, "|") && len(trimmed) > 1 && trimmed[0] == '|' {
			flushList()
			if isSeparatorRow(trimmed) && currentTable != nil && len(currentTable.rows) == 1 {
				continue
			}
			cells := parsePipeRow(trimmed)
			if currentTable == nil {
				currentTable = &mdBlock{kind: "table"}
			}
			currentTable.rows = append(currentTable.rows, cells)
			continue
		}
		flushTable()

		if trimmed == "" {
			flushList()
			continue
		}
		if strings.HasPrefix(trimmed, "### ") {
			flushList()
			blocks = append(blocks, mdBlock{kind: "h3", text: strings.TrimPrefix(trimmed, "### ")})
		} else if strings.HasPrefix(trimmed, "## ") {
			flushList()
			blocks = append(blocks, mdBlock{kind: "h2", text: strings.TrimPrefix(trimmed, "## ")})
		} else if strings.HasPrefix(trimmed, "# ") {
			flushList()
			blocks = append(blocks, mdBlock{kind: "h1", text: strings.TrimPrefix(trimmed, "# ")})
		} else if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			if currentList == nil || currentList.kind != "ul" {
				flushList()
				currentList = &mdBlock{kind: "ul"}
			}
			currentList.items = append(currentList.items, trimmed[2:])
		} else if olMatch := reOrderedItem.FindStringSubmatch(trimmed); olMatch != nil {
			if currentList == nil || currentList.kind != "ol" {
				flushList()
				currentList = &mdBlock{kind: "ol"}
			}
			currentList.items = append(currentList.items, olMatch[2])
		} else {
			flushList()
			blocks = append(blocks, mdBlock{kind: "p", text: trimmed})
		}
	}
	flushList()
	flushTable()
	return blocks
}

func parsePipeRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

func isSeparatorRow(line string) bool {
	cleaned := strings.ReplaceAll(line, "|", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	cleaned = strings.ReplaceAll(cleaned, ":", "")
	cleaned = strings.TrimSpace(cleaned)
	return cleaned == ""
}

type mdInline struct {
	text string
	bold bool
	ital bool
}

func parseInline(text string) []mdInline {
	var runs []mdInline
	re := regexp.MustCompile(`\*\*\*(.+?)\*\*\*|\*\*(.+?)\*\*|\*(.+?)\*`)
	last := 0
	for _, loc := range re.FindAllStringSubmatchIndex(text, -1) {
		if loc[0] > last {
			runs = append(runs, mdInline{text: text[last:loc[0]]})
		}
		if loc[2] >= 0 {
			runs = append(runs, mdInline{text: text[loc[2]:loc[3]], bold: true, ital: true})
		} else if loc[4] >= 0 {
			runs = append(runs, mdInline{text: text[loc[4]:loc[5]], bold: true})
		} else if loc[6] >= 0 {
			runs = append(runs, mdInline{text: text[loc[6]:loc[7]], ital: true})
		}
		last = loc[1]
	}
	if last < len(text) {
		runs = append(runs, mdInline{text: text[last:]})
	}
	if len(runs) == 0 {
		runs = append(runs, mdInline{text: text})
	}
	return runs
}
