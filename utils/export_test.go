package utils

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"strings"
	"testing"
)

type exportRecord struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Score  *int   `json:"score,omitempty"`
	hidden string
}

type exportInnerRecord struct {
	ID     int `json:"id"`
	inners map[string]any
}

func (r *exportInnerRecord) InnerFields() map[string]any {
	return r.inners
}

func TestCSVAndExcelIncludeInnerFieldsWithTablePrefix(t *testing.T) {
	records := []exportInnerRecord{{
		ID:     7,
		inners: map[string]any{"cliente.id": 42, "cliente.razao": "Cliente A"},
	}}

	csvData, err := ToCSV(records)
	if err != nil {
		t.Fatalf("ToCSV() error = %v", err)
	}
	csvRows, err := csv.NewReader(bytes.NewReader(csvData)).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	wantCSV := [][]string{
		{"id", "cliente.id", "cliente.razao"},
		{"7", "42", "Cliente A"},
	}
	if len(csvRows) != len(wantCSV) {
		t.Fatalf("CSV rows = %#v; want %#v", csvRows, wantCSV)
	}
	for rowIndex := range wantCSV {
		if strings.Join(csvRows[rowIndex], "|") != strings.Join(wantCSV[rowIndex], "|") {
			t.Errorf("CSV row %d = %#v; want %#v", rowIndex, csvRows[rowIndex], wantCSV[rowIndex])
		}
	}

	excelData, err := ToExcel(records)
	if err != nil {
		t.Fatalf("ToExcel() error = %v", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(excelData), int64(len(excelData)))
	if err != nil {
		t.Fatalf("open Excel archive: %v", err)
	}
	for _, file := range archive.File {
		if file.Name != "xl/worksheets/sheet1.xml" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatalf("open worksheet: %v", err)
		}
		sheet, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("read worksheet: %v", readErr)
		}
		if closeErr != nil {
			t.Fatalf("close worksheet: %v", closeErr)
		}
		for _, expected := range []string{"cliente.id", "cliente.razao", "Cliente A"} {
			if !strings.Contains(string(sheet), expected) {
				t.Errorf("Excel worksheet missing %q: %s", expected, sheet)
			}
		}
		return
	}
	t.Fatal("Excel worksheet not found")
}

func TestToCSV(t *testing.T) {
	score := 9
	records := []exportRecord{
		{ID: 1, Name: "A, B", Active: true, Score: &score},
		{ID: 2, Name: "second", Active: false},
	}

	data, err := ToCSV(records)
	if err != nil {
		t.Fatalf("ToCSV() error = %v", err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}

	want := [][]string{
		{"id", "name", "active", "score"},
		{"1", "A, B", "true", "9"},
		{"2", "second", "false", ""},
	}
	if len(rows) != len(want) {
		t.Fatalf("CSV rows = %#v; want %#v", rows, want)
	}
	for rowIndex := range want {
		if strings.Join(rows[rowIndex], "|") != strings.Join(want[rowIndex], "|") {
			t.Errorf("CSV row %d = %#v; want %#v", rowIndex, rows[rowIndex], want[rowIndex])
		}
	}
}

func TestToJSON(t *testing.T) {
	data, err := ToJSON(exportRecord{ID: 7, Name: "test", Active: true})
	if err != nil {
		t.Fatalf("ToJSON() error = %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if decoded["id"] != float64(7) || decoded["name"] != "test" || decoded["active"] != true {
		t.Errorf("JSON result = %s", data)
	}
	if _, exists := decoded["hidden"]; exists {
		t.Errorf("JSON result includes unexported field: %s", data)
	}
}

func TestToExcelCreatesWorkbook(t *testing.T) {
	data, err := ToExcel([]exportRecord{{ID: 3, Name: "A&B", Active: true}})
	if err != nil {
		t.Fatalf("ToExcel() error = %v", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("invalid XLSX archive: %v", err)
	}
	var worksheet string
	for _, file := range archive.File {
		if file.Name != "xl/worksheets/sheet1.xml" {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatalf("open worksheet: %v", err)
		}
		content, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("read worksheet: %v", readErr)
		}
		if closeErr != nil {
			t.Fatalf("close worksheet: %v", closeErr)
		}
		worksheet = string(content)
	}
	for _, expected := range []string{`<t xml:space="preserve">id</t>`, "A&amp;B", `t="b"><v>1</v>`} {
		if !strings.Contains(worksheet, expected) {
			t.Errorf("worksheet does not contain %q: %s", expected, worksheet)
		}
	}
}

func TestExportRejectsNilInput(t *testing.T) {
	if _, err := ToCSV(nil); err == nil {
		t.Error("ToCSV(nil) should return an error")
	}
	if _, err := ToExcel(nil); err == nil {
		t.Error("ToExcel(nil) should return an error")
	}
}
