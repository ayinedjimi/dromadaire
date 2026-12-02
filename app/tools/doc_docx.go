//go:build windows || darwin

package tools

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type DocxTool struct {
	WorkingDir string
}

func (d *DocxTool) Name() string { return "create_document" }

func (d *DocxTool) Description() string {
	return "Create a Word (.docx) or PDF (.pdf) document from Markdown content. Use when the user asks for a report, letter, memo, invoice, summary or any downloadable document. The content parameter accepts Markdown: # headings, **bold**, *italic*, - lists, 1. numbered lists, | tables |."
}

func (d *DocxTool) Prompt() string {
	return `You have a create_document tool that generates Word (.docx) or PDF (.pdf) files.
When the user asks you to create a document, report, letter, memo, invoice, CV, or any file they can download and print, use this tool.
Write the content in Markdown: # for titles, ## for sections, **bold**, *italic*, - bullet lists, 1. numbered lists, and | pipe | tables |.
Always provide a meaningful filename (e.g. "rapport-audit.docx"). The file is saved to the user's Documents/Dromadaire folder.`
}

func (d *DocxTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"format": map[string]any{
				"type":        "string",
				"enum":        []string{"docx", "pdf"},
				"description": "Output format: docx for Word, pdf for PDF",
			},
			"filename": map[string]any{
				"type":        "string",
				"description": "Desired filename (e.g. rapport.docx). Extension is forced to match format.",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "Document content in Markdown format. Supports: # headings, **bold**, *italic*, - lists, 1. numbered, | tables |",
			},
			"title": map[string]any{
				"type":        "string",
				"description": "Optional document title displayed at the top",
			},
		},
		"required": []string{"format", "filename", "content"},
	}
}

func (d *DocxTool) Execute(ctx context.Context, args map[string]any) (any, string, error) {
	format, _ := args["format"].(string)
	filename, _ := args["filename"].(string)
	content, _ := args["content"].(string)
	title, _ := args["title"].(string)

	if content == "" {
		return nil, "", fmt.Errorf("content parameter is required")
	}
	if filename == "" {
		filename = "document"
	}

	const maxContent = 200_000
	if len(content) > maxContent {
		content = string([]rune(content)[:maxContent])
	}

	if title != "" && !strings.HasPrefix(content, "# ") {
		content = "# " + title + "\n\n" + content
	}

	outDir, err := resolveOutputDir(d.WorkingDir)
	if err != nil {
		return nil, "", fmt.Errorf("cannot create output directory: %w", err)
	}

	switch format {
	case "pdf":
		return d.generatePDF(outDir, filename, content)
	default:
		return d.generateDocx(outDir, filename, content)
	}
}

func (d *DocxTool) generateDocx(outDir, filename, content string) (any, string, error) {
	filename = sanitizeFilename(filename, ".docx")
	outPath := uniquePath(outDir, filename)

	blocks := parseSimpleMarkdown(content)

	var body bytes.Buffer
	body.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
            xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<w:body>
`)

	for _, b := range blocks {
		switch b.kind {
		case "h1":
			writeDocxParagraph(&body, b.text, "Heading1")
		case "h2":
			writeDocxParagraph(&body, b.text, "Heading2")
		case "h3":
			writeDocxParagraph(&body, b.text, "Heading3")
		case "p":
			writeDocxParagraph(&body, b.text, "")
		case "ul":
			for _, item := range b.items {
				writeDocxListItem(&body, item, false, 0)
			}
		case "ol":
			for i, item := range b.items {
				writeDocxListItem(&body, item, true, i+1)
			}
		case "table":
			writeDocxTable(&body, b.rows)
		}
	}

	body.WriteString(`</w:body></w:document>`)

	buf, err := buildDocxZip(body.Bytes())
	if err != nil {
		return nil, "", fmt.Errorf("failed to build docx: %w", err)
	}

	if err := os.WriteFile(outPath, buf, 0o644); err != nil {
		return nil, "", fmt.Errorf("failed to write file: %w", err)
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
		"format": "docx",
		"size":   size,
	}
	text := fmt.Sprintf("Document Word cree : %s (%d octets)\nChemin : %s", filepath.Base(outPath), size, outPath)
	return result, text, nil
}

func (d *DocxTool) generatePDF(outDir, filename, content string) (any, string, error) {
	filename = sanitizeFilename(filename, ".pdf")
	outPath := uniquePath(outDir, filename)

	blocks := parseSimpleMarkdown(content)
	buf, err := renderPDF(blocks)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate PDF: %w", err)
	}

	if err := os.WriteFile(outPath, buf, 0o644); err != nil {
		return nil, "", fmt.Errorf("failed to write file: %w", err)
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
		"format": "pdf",
		"size":   size,
	}
	text := fmt.Sprintf("Document PDF cree : %s (%d octets)\nChemin : %s", filepath.Base(outPath), size, outPath)
	return result, text, nil
}

func escXML(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func writeDocxRuns(w *bytes.Buffer, text string) {
	runs := parseInline(text)
	for _, r := range runs {
		w.WriteString(`<w:r>`)
		if r.bold || r.ital {
			w.WriteString(`<w:rPr>`)
			if r.bold {
				w.WriteString(`<w:b/>`)
			}
			if r.ital {
				w.WriteString(`<w:i/>`)
			}
			w.WriteString(`</w:rPr>`)
		}
		w.WriteString(`<w:t xml:space="preserve">`)
		w.WriteString(escXML(r.text))
		w.WriteString(`</w:t></w:r>`)
	}
}

func writeDocxParagraph(w *bytes.Buffer, text, style string) {
	w.WriteString(`<w:p>`)
	if style != "" {
		w.WriteString(`<w:pPr><w:pStyle w:val="` + style + `"/></w:pPr>`)
	}
	writeDocxRuns(w, text)
	w.WriteString(`</w:p>`)
}

func writeDocxListItem(w *bytes.Buffer, text string, numbered bool, num int) {
	w.WriteString(`<w:p><w:pPr>`)
	if numbered {
		w.WriteString(`<w:pStyle w:val="ListNumber"/>`)
	} else {
		w.WriteString(`<w:pStyle w:val="ListBullet"/>`)
	}
	w.WriteString(`<w:ind w:left="720" w:hanging="360"/>`)
	w.WriteString(`</w:pPr>`)
	if numbered {
		w.WriteString(`<w:r><w:t xml:space="preserve">` + escXML(fmt.Sprintf("%d. ", num)) + `</w:t></w:r>`)
	} else {
		w.WriteString(`<w:r><w:t xml:space="preserve">` + "• " + `</w:t></w:r>`)
	}
	writeDocxRuns(w, text)
	w.WriteString(`</w:p>`)
}

func writeDocxTable(w *bytes.Buffer, rows [][]string) {
	nCols := 0
	for _, row := range rows {
		if len(row) > nCols {
			nCols = len(row)
		}
	}
	if nCols == 0 {
		return
	}

	w.WriteString(`<w:tbl><w:tblPr><w:tblBorders>`)
	for _, side := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
		fmt.Fprintf(w, `<w:%s w:val="single" w:sz="4" w:space="0" w:color="999999"/>`, side)
	}
	w.WriteString(`</w:tblBorders><w:tblW w:w="0" w:type="auto"/></w:tblPr>`)

	w.WriteString(`<w:tblGrid>`)
	colW := 9000 / nCols
	for c := 0; c < nCols; c++ {
		fmt.Fprintf(w, `<w:gridCol w:w="%d"/>`, colW)
	}
	w.WriteString(`</w:tblGrid>`)

	for i, row := range rows {
		w.WriteString(`<w:tr>`)
		for c := 0; c < nCols; c++ {
			cell := ""
			if c < len(row) {
				cell = row[c]
			}
			w.WriteString(`<w:tc><w:p>`)
			if i == 0 {
				w.WriteString(`<w:pPr><w:rPr><w:b/></w:rPr></w:pPr>`)
			}
			w.WriteString(`<w:r>`)
			if i == 0 {
				w.WriteString(`<w:rPr><w:b/></w:rPr>`)
			}
			w.WriteString(`<w:t xml:space="preserve">`)
			w.WriteString(escXML(cell))
			w.WriteString(`</w:t></w:r></w:p></w:tc>`)
		}
		w.WriteString(`</w:tr>`)
	}
	w.WriteString(`</w:tbl>`)
}

func buildDocxZip(documentXML []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml": contentTypesXML,
		"_rels/.rels":         relsXML,
		"word/_rels/document.xml.rels": wordRelsXML,
		"word/styles.xml":    stylesXML,
	}
	for name, content := range files {
		fw, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			return nil, err
		}
	}

	fw, err := zw.Create("word/document.xml")
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(documentXML); err != nil {
		return nil, err
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const contentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

const relsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const wordRelsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
</Relationships>`

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:style w:type="paragraph" w:styleId="Normal" w:default="1">
    <w:name w:val="Normal"/>
    <w:rPr><w:sz w:val="24"/><w:szCs w:val="24"/></w:rPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading1">
    <w:name w:val="heading 1"/>
    <w:basedOn w:val="Normal"/>
    <w:pPr><w:spacing w:before="360" w:after="120"/></w:pPr>
    <w:rPr><w:b/><w:sz w:val="48"/><w:szCs w:val="48"/><w:color w:val="1F4E79"/></w:rPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading2">
    <w:name w:val="heading 2"/>
    <w:basedOn w:val="Normal"/>
    <w:pPr><w:spacing w:before="240" w:after="80"/></w:pPr>
    <w:rPr><w:b/><w:sz w:val="36"/><w:szCs w:val="36"/><w:color w:val="2E75B6"/></w:rPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading3">
    <w:name w:val="heading 3"/>
    <w:basedOn w:val="Normal"/>
    <w:pPr><w:spacing w:before="180" w:after="60"/></w:pPr>
    <w:rPr><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/><w:color w:val="4472C4"/></w:rPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="ListBullet">
    <w:name w:val="List Bullet"/>
    <w:basedOn w:val="Normal"/>
    <w:pPr><w:numPr><w:numId w:val="0"/></w:numPr></w:pPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="ListNumber">
    <w:name w:val="List Number"/>
    <w:basedOn w:val="Normal"/>
    <w:pPr><w:numPr><w:numId w:val="0"/></w:numPr></w:pPr>
  </w:style>
</w:styles>`
