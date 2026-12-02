//go:build windows || darwin

package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

type XlsxTool struct {
	WorkingDir string
}

func (x *XlsxTool) Name() string { return "create_spreadsheet" }

func (x *XlsxTool) Description() string {
	return "Create an Excel (.xlsx) spreadsheet with one or more sheets containing headers and data rows. Use when the user asks for a table, spreadsheet, budget, invoice, data export, tracker, or any tabular file."
}

func (x *XlsxTool) Prompt() string {
	return `You have a create_spreadsheet tool that generates Excel (.xlsx) files.
When the user asks for a spreadsheet, table, budget, invoice, tracker, data export, or CSV-like output, use this tool instead of printing a table in chat.
Provide sheets as an array: each sheet has a name, optional headers, and rows (array of arrays).
Numeric values become Excel numbers. Values starting with = become formulas. The file is saved to Documents/Dromadaire.`
}

func (x *XlsxTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"filename": map[string]any{
				"type":        "string",
				"description": "Desired filename (e.g. budget-2024.xlsx)",
			},
			"sheets": map[string]any{
				"type":        "array",
				"description": "Array of sheet definitions",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name": map[string]any{
							"type":        "string",
							"description": "Sheet name (max 31 chars)",
						},
						"headers": map[string]any{
							"type":        "array",
							"items":       map[string]any{"type": "string"},
							"description": "Optional column headers",
						},
						"rows": map[string]any{
							"type":        "array",
							"description": "Data rows, each an array of values",
							"items": map[string]any{
								"type":  "array",
								"items": map[string]any{},
							},
						},
					},
					"required": []string{"name", "rows"},
				},
			},
		},
		"required": []string{"filename", "sheets"},
	}
}

type sheetDef struct {
	Name    string          `json:"name"`
	Headers []string        `json:"headers"`
	Rows    [][]interface{} `json:"rows"`
}

func (x *XlsxTool) Execute(ctx context.Context, args map[string]any) (any, string, error) {
	filename, _ := args["filename"].(string)
	if filename == "" {
		filename = "spreadsheet.xlsx"
	}
	filename = sanitizeFilename(filename, ".xlsx")

	sheetsRaw, ok := args["sheets"]
	if !ok {
		return nil, "", fmt.Errorf("sheets parameter is required")
	}

	var sheets []sheetDef
	sheetsJSON, err := json.Marshal(sheetsRaw)
	if err != nil {
		return nil, "", fmt.Errorf("invalid sheets parameter: %w", err)
	}
	if err := json.Unmarshal(sheetsJSON, &sheets); err != nil {
		return nil, "", fmt.Errorf("invalid sheets format: %w", err)
	}

	if len(sheets) == 0 {
		return nil, "", fmt.Errorf("at least one sheet is required")
	}

	const maxRows = 50000
	const maxSheets = 20

	if len(sheets) > maxSheets {
		sheets = sheets[:maxSheets]
	}

	outDir, err := resolveOutputDir(x.WorkingDir)
	if err != nil {
		return nil, "", fmt.Errorf("cannot create output directory: %w", err)
	}
	outPath := uniquePath(outDir, filename)

	f := excelize.NewFile()
	defer f.Close()

	usedNames := make(map[string]int)
	totalRows := 0

	for i, s := range sheets {
		name := sanitizeSheetName(s.Name)
		if name == "" {
			name = fmt.Sprintf("Feuille%d", i+1)
		}
		key := strings.ToLower(name)
		if n, exists := usedNames[key]; exists {
			usedNames[key] = n + 1
			name = fmt.Sprintf("%s_%d", name, n+1)
		} else {
			usedNames[key] = 1
		}

		var sheetName string
		if i == 0 {
			if err := f.SetSheetName("Sheet1", name); err != nil {
				return nil, "", fmt.Errorf("cannot rename sheet: %w", err)
			}
			sheetName = name
		} else {
			if _, err := f.NewSheet(name); err != nil {
				return nil, "", fmt.Errorf("cannot create sheet %q: %w", name, err)
			}
			sheetName = name
		}

		rowNum := 1
		if len(s.Headers) > 0 {
			for c, h := range s.Headers {
				cell, _ := excelize.CoordinatesToCellName(c+1, rowNum)
				f.SetCellValue(sheetName, cell, h)
				style, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
				f.SetCellStyle(sheetName, cell, cell, style)
			}
			rowNum++
		}

		rowCount := len(s.Rows)
		if rowCount > maxRows {
			rowCount = maxRows
		}
		for r := 0; r < rowCount; r++ {
			row := s.Rows[r]
			for c, val := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, rowNum)
				switch v := val.(type) {
				case float64:
					f.SetCellValue(sheetName, cell, v)
				case string:
					f.SetCellValue(sheetName, cell, v)
				default:
					f.SetCellValue(sheetName, cell, fmt.Sprintf("%v", val))
				}
			}
			rowNum++
		}
		totalRows += rowCount
	}

	if err := f.SaveAs(outPath); err != nil {
		return nil, "", fmt.Errorf("failed to save xlsx: %w", err)
	}

	fi, _ := os.Stat(outPath)
	size := int64(0)
	if fi != nil {
		size = fi.Size()
	}

	result := map[string]any{
		"kind":   "file",
		"name":   filepath.Base(outPath),
		"path":   outPath,
		"format": "xlsx",
		"size":   size,
		"sheets": len(sheets),
		"rows":   totalRows,
	}
	text := fmt.Sprintf("Fichier Excel cree : %s (%d feuilles, %d lignes, %d octets)\nChemin : %s",
		filepath.Base(outPath), len(sheets), totalRows, size, outPath)
	return result, text, nil
}

func sanitizeSheetName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`[]:*?/\`, r) {
			return '_'
		}
		return r
	}, name)
	runes := []rune(name)
	if len(runes) > 31 {
		name = string(runes[:31])
	}
	return name
}
