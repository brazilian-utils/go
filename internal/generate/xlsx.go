package generate

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// maxColumns is the number of columns a worksheet can hold, A to XFD.
const maxColumns = 16384

// maxRows is the number of rows a worksheet can hold.
const maxRows = 1 << 20

// Sheet is one worksheet, every cell as text and an absent cell as "".
type Sheet struct {
	Name string
	Rows [][]string
}

// xlsxText is a string of a workbook, in one piece or in styled runs. The
// phonetic readings (rPh) are not part of the text.
type xlsxText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (text xlsxText) String() string {
	joined := text.Text
	for _, run := range text.Runs {
		joined += run.Text
	}
	return joined
}

type xlsxRow struct {
	Number int `xml:"r,attr"`
	Cells  []struct {
		Reference string   `xml:"r,attr"`
		Type      string   `xml:"t,attr"`
		Value     string   `xml:"v"`
		Inline    xlsxText `xml:"is"`
	} `xml:"c"`
}

// ReadXlsx reads the sheets of an .xlsx workbook in the order of their tabs,
// enough of the format for the plain tables the government publishes.
func ReadXlsx(raw []byte) ([]Sheet, error) {
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("workbook: %w", err)
	}

	var workbook struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			ID   string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	var relations struct {
		Relations []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	var shared struct {
		Items []xlsxText `xml:"si"`
	}
	if err := readPart(archive, "xl/workbook.xml", &workbook); err != nil {
		return nil, err
	}
	if err := readPart(archive, "xl/_rels/workbook.xml.rels", &relations); err != nil {
		return nil, err
	}
	// A workbook whose cells are all inline has no shared strings.
	if hasPart(archive, "xl/sharedStrings.xml") {
		if err := readPart(archive, "xl/sharedStrings.xml", &shared); err != nil {
			return nil, err
		}
	}
	targets := map[string]string{}
	for _, relation := range relations.Relations {
		targets[relation.ID] = relation.Target
	}

	sheets := make([]Sheet, 0, len(workbook.Sheets))
	for _, entry := range workbook.Sheets {
		target := targets[entry.ID]
		if !strings.HasPrefix(target, "/") {
			target = path.Join("/xl", target)
		}
		var worksheet struct {
			Rows []xlsxRow `xml:"sheetData>row"`
		}
		if err := readPart(archive, strings.TrimPrefix(target, "/"), &worksheet); err != nil {
			return nil, fmt.Errorf("sheet %s: %w", entry.Name, err)
		}
		rows, err := readRows(worksheet.Rows, shared.Items)
		if err != nil {
			return nil, fmt.Errorf("sheet %s: %w", entry.Name, err)
		}
		sheets = append(sheets, Sheet{Name: entry.Name, Rows: rows})
	}
	return sheets, nil
}

// readRows places every cell by its reference, so that a skipped row or
// column leaves a gap instead of shifting the table.
func readRows(source []xlsxRow, shared []xlsxText) ([][]string, error) {
	var rows [][]string
	for _, row := range source {
		number := row.Number
		if number == 0 {
			number = len(rows) + 1
		}
		if number <= len(rows) || number > maxRows {
			return nil, fmt.Errorf("unexpected row %d", number)
		}
		var cells []string
		for _, cell := range row.Cells {
			column := columnIndex(cell.Reference)
			if column < 0 || column >= maxColumns {
				return nil, fmt.Errorf("unexpected cell %q", cell.Reference)
			}
			value := cell.Value
			switch cell.Type {
			case "inlineStr":
				value = cell.Inline.String()
			case "s":
				index, err := strconv.Atoi(value)
				if err != nil || index < 0 || index >= len(shared) {
					return nil, fmt.Errorf("cell %s has no shared string %q", cell.Reference, value)
				}
				value = shared[index].String()
			}
			for len(cells) <= column {
				cells = append(cells, "")
			}
			cells[column] = value
		}
		for len(rows) < number-1 {
			rows = append(rows, nil)
		}
		rows = append(rows, cells)
	}
	return rows, nil
}

// columnIndex turns a cell reference into a zero based column: A1 is 0, AA1
// is 26. It returns -1 when there is no column.
func columnIndex(reference string) int {
	index := 0
	for _, letter := range reference {
		if letter < 'A' || letter > 'Z' || index > maxColumns {
			break
		}
		index = index*26 + int(letter-'A') + 1
	}
	return index - 1
}

func hasPart(archive *zip.Reader, name string) bool {
	for _, file := range archive.File {
		if file.Name == name {
			return true
		}
	}
	return false
}

func readPart(archive *zip.Reader, name string, part interface{}) error {
	file, err := archive.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := xml.NewDecoder(io.LimitReader(file, maxBody)).Decode(part); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
