//go:build windows || darwin

package tools

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/go-pdf/fpdf"
	"golang.org/x/text/unicode/norm"
)

func renderPDF(blocks []mdBlock) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 20)
	rawTr := pdf.UnicodeTranslatorFromDescriptor("")
	tr := func(s string) string { return rawTr(norm.NFC.String(s)) }
	pdf.AddPage()

	pdf.SetFont("Helvetica", "", 11)

	for _, b := range blocks {
		switch b.kind {
		case "h1":
			pdf.Ln(4)
			pdf.SetFont("Helvetica", "B", 22)
			pdf.SetTextColor(31, 78, 121)
			writePDFInlineText(pdf, tr, b.text, "Helvetica", 22, "B")
			pdf.Ln(8)
			pdf.SetTextColor(0, 0, 0)
		case "h2":
			pdf.Ln(3)
			pdf.SetFont("Helvetica", "B", 16)
			pdf.SetTextColor(46, 117, 182)
			writePDFInlineText(pdf, tr, b.text, "Helvetica", 16, "B")
			pdf.Ln(6)
			pdf.SetTextColor(0, 0, 0)
		case "h3":
			pdf.Ln(2)
			pdf.SetFont("Helvetica", "B", 13)
			pdf.SetTextColor(68, 114, 196)
			writePDFInlineText(pdf, tr, b.text, "Helvetica", 13, "B")
			pdf.Ln(5)
			pdf.SetTextColor(0, 0, 0)
		case "p":
			pdf.SetFont("Helvetica", "", 11)
			writePDFInlineText(pdf, tr, b.text, "Helvetica", 11)
			pdf.Ln(5)
		case "ul":
			pdf.SetFont("Helvetica", "", 11)
			for _, item := range b.items {
				pdf.SetX(pdf.GetX() + 8)
				pdf.Write(5, tr("• "))
				writePDFInlineText(pdf, tr, item, "Helvetica", 11)
				pdf.Ln(5)
			}
			pdf.Ln(2)
		case "ol":
			pdf.SetFont("Helvetica", "", 11)
			for i, item := range b.items {
				pdf.SetX(pdf.GetX() + 8)
				pdf.Write(5, tr(strconv.Itoa(i+1)+". "))
				writePDFInlineText(pdf, tr, item, "Helvetica", 11)
				pdf.Ln(5)
			}
			pdf.Ln(2)
		case "table":
			renderPDFTable(pdf, tr, b.rows)
			pdf.Ln(4)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writePDFInlineText(pdf *fpdf.Fpdf, tr func(string) string, text, family string, size float64, baseStyles ...string) {
	baseStyle := ""
	if len(baseStyles) > 0 {
		baseStyle = baseStyles[0]
	}
	baseBold := strings.Contains(baseStyle, "B")
	baseItal := strings.Contains(baseStyle, "I")

	runs := parseInline(text)
	lineH := size * 0.45
	if lineH < 5 {
		lineH = 5
	}

	for _, r := range runs {
		bold := baseBold || r.bold
		ital := baseItal || r.ital
		style := ""
		if bold && ital {
			style = "BI"
		} else if bold {
			style = "B"
		} else if ital {
			style = "I"
		}
		pdf.SetFont(family, style, size)
		pdf.Write(lineH, tr(r.text))
	}
}

func renderPDFTable(pdf *fpdf.Fpdf, tr func(string) string, rows [][]string) {
	if len(rows) == 0 {
		return
	}

	w, _ := pdf.GetPageSize()
	marginL, _, marginR, _ := pdf.GetMargins()
	tableW := w - marginL - marginR

	nCols := 0
	for _, row := range rows {
		if len(row) > nCols {
			nCols = len(row)
		}
	}
	if nCols == 0 {
		return
	}
	colW := tableW / float64(nCols)

	for i, row := range rows {
		for c := 0; c < nCols; c++ {
			cell := ""
			if c < len(row) {
				cell = row[c]
			}
			if i == 0 {
				pdf.SetFont("Helvetica", "B", 10)
				pdf.SetFillColor(230, 230, 230)
				pdf.CellFormat(colW, 7, tr(cell), "1", 0, "C", true, 0, "")
			} else {
				pdf.SetFont("Helvetica", "", 10)
				pdf.CellFormat(colW, 7, tr(cell), "1", 0, "L", false, 0, "")
			}
		}
		pdf.Ln(-1)
	}
}
