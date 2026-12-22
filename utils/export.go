package utils

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

func ToJSON(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode JSON: %w", err)
	}
	return data, nil
}

func ToCSV(value any) ([]byte, error) {
	headers, rows, err := tableData(value)
	if err != nil {
		return nil, err
	}

	var output bytes.Buffer
	writer := csv.NewWriter(&output)
	if len(headers) > 0 {
		if err := writer.Write(headers); err != nil {
			return nil, fmt.Errorf("write CSV header: %w", err)
		}
	}
	for rowIndex, row := range rows {
		cells := make([]string, len(headers))
		for columnIndex, cell := range row {
			cellText, err := exportString(cell)
			if err != nil {
				return nil, fmt.Errorf("encode CSV cell at row %d column %d: %w", rowIndex+1, columnIndex+1, err)
			}
			cells[columnIndex] = cellText
		}
		if err := writer.Write(cells); err != nil {
			return nil, fmt.Errorf("write CSV row %d: %w", rowIndex+1, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush CSV output: %w", err)
	}
	return output.Bytes(), nil
}

func ToExcel(value any) ([]byte, error) {
	headers, rows, err := tableData(value)
	if err != nil {
		return nil, err
	}

	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	entries := []struct {
		name string
		body string
	}{
		{
			name: "[Content_Types].xml",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
</Types>`,
		},
		{
			name: "_rels/.rels",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`,
		},
		{
			name: "xl/workbook.xml",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<sheets><sheet name="Dados" sheetId="1" r:id="rId1"/></sheets>
</workbook>`,
		},
		{
			name: "xl/_rels/workbook.xml.rels",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
</Relationships>`,
		},
	}
	for _, entry := range entries {
		if err := writeZipEntry(archive, entry.name, entry.body); err != nil {
			_ = archive.Close()
			return nil, err
		}
	}

	sheet, err := makeWorksheet(headers, rows)
	if err != nil {
		_ = archive.Close()
		return nil, err
	}
	if err := writeZipEntry(archive, "xl/worksheets/sheet1.xml", sheet); err != nil {
		_ = archive.Close()
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, fmt.Errorf("finish Excel workbook: %w", err)
	}
	return output.Bytes(), nil
}

func tableData(value any) ([]string, [][]any, error) {
	root, err := indirect(reflect.ValueOf(value))
	if err != nil {
		return nil, nil, fmt.Errorf("export table: %w", err)
	}
	if !root.IsValid() {
		return nil, nil, fmt.Errorf("export table: value cannot be nil")
	}

	if root.Kind() != reflect.Slice && root.Kind() != reflect.Array {
		headers, values, scalar, err := recordData(root)
		if err != nil {
			return nil, nil, err
		}
		if scalar {
			return []string{"value"}, [][]any{{root.Interface()}}, nil
		}
		row := make([]any, len(headers))
		for i, header := range headers {
			row[i] = values[header]
		}
		return headers, [][]any{row}, nil
	}

	headers := make([]string, 0)
	rows := make([]map[string]any, 0, root.Len())
	scalarRows := false
	for i := 0; i < root.Len(); i++ {
		record, err := indirect(root.Index(i))
		if err != nil {
			return nil, nil, fmt.Errorf("export row %d: %w", i+1, err)
		}
		if !record.IsValid() {
			rows = append(rows, map[string]any{})
			continue
		}
		recordHeaders, values, scalar, err := recordData(record)
		if err != nil {
			return nil, nil, fmt.Errorf("export row %d: %w", i+1, err)
		}
		if i == 0 {
			scalarRows = scalar
		} else if scalar != scalarRows {
			return nil, nil, fmt.Errorf("export rows must have the same record shape")
		}
		if scalar {
			values = map[string]any{"value": record.Interface()}
			recordHeaders = []string{"value"}
		}
		for _, header := range recordHeaders {
			if !contains(headers, header) {
				headers = append(headers, header)
			}
		}
		rows = append(rows, values)
	}

	if root.Len() == 0 {
		elementType := root.Type().Elem()
		for elementType.Kind() == reflect.Pointer {
			elementType = elementType.Elem()
		}
		if elementType.Kind() == reflect.Struct {
			headers = structHeaders(elementType)
		}
	}

	result := make([][]any, len(rows))
	for rowIndex, row := range rows {
		result[rowIndex] = make([]any, len(headers))
		for columnIndex, header := range headers {
			result[rowIndex][columnIndex] = row[header]
		}
	}
	return headers, result, nil
}

func recordData(record reflect.Value) ([]string, map[string]any, bool, error) {
	if record.Kind() == reflect.Struct {
		headers := structHeaders(record.Type())
		values := make(map[string]any, len(headers))
		for index := 0; index < record.NumField(); index++ {
			fieldInfo := record.Type().Field(index)
			if !fieldInfo.IsExported() {
				continue
			}
			name := exportFieldName(fieldInfo)
			if name == "" {
				continue
			}
			values[name] = record.Field(index).Interface()
		}
		if record.CanAddr() && record.Addr().CanInterface() {
			if innerFields, ok := record.Addr().Interface().(interface{ InnerFields() map[string]any }); ok {
				fields := innerFields.InnerFields()
				names := make([]string, 0, len(fields))
				for name := range fields {
					names = append(names, name)
				}
				sort.Strings(names)
				for _, name := range names {
					if !contains(headers, name) {
						headers = append(headers, name)
					}
					values[name] = fields[name]
				}
			}
		}
		return headers, values, false, nil
	}
	if record.Kind() == reflect.Map {
		if record.Type().Key().Kind() != reflect.String {
			return nil, nil, false, fmt.Errorf("map records must have string keys")
		}
		headers := make([]string, 0, record.Len())
		values := make(map[string]any, record.Len())
		iter := record.MapRange()
		for iter.Next() {
			name := iter.Key().String()
			headers = append(headers, name)
			values[name] = iter.Value().Interface()
		}
		sort.Strings(headers)
		return headers, values, false, nil
	}
	return nil, nil, true, nil
}

func structHeaders(recordType reflect.Type) []string {
	headers := make([]string, 0, recordType.NumField())
	for index := 0; index < recordType.NumField(); index++ {
		field := recordType.Field(index)
		if !field.IsExported() {
			continue
		}
		name := exportFieldName(field)
		if name != "" {
			headers = append(headers, name)
		}
	}
	return headers
}

func exportFieldName(field reflect.StructField) string {
	tag := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
	if tag == "-" {
		return ""
	}
	if tag != "" {
		return tag
	}
	return field.Name
}

func indirect(value reflect.Value) (reflect.Value, error) {
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface) {
		if value.IsNil() {
			return reflect.Value{}, fmt.Errorf("cannot export a nil value")
		}
		value = value.Elem()
	}
	return value, nil
}

func exportString(value any) (string, error) {
	if value == nil {
		return "", nil
	}
	valueRef := reflect.ValueOf(value)
	if (valueRef.Kind() == reflect.Pointer || valueRef.Kind() == reflect.Interface) && valueRef.IsNil() {
		return "", nil
	}
	reflected, err := indirect(valueRef)
	if err != nil {
		return "", err
	}
	if reflected.CanInterface() {
		value = reflected.Interface()
	}
	switch reflected.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(reflected.Bool()), nil
	case reflect.String:
		return reflected.String(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(reflected.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(reflected.Uint(), 10), nil
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(reflected.Float(), 'g', -1, reflected.Type().Bits()), nil
	}
	if stringer, ok := value.(fmt.Stringer); ok {
		return stringer.String(), nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("marshal cell value: %w", err)
	}
	if len(data) > 1 && data[0] == '"' {
		var text string
		if json.Unmarshal(data, &text) == nil {
			return text, nil
		}
	}
	return string(data), nil
}

func makeWorksheet(headers []string, rows [][]any) (string, error) {
	var sheet strings.Builder
	sheet.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)

	if len(headers) > 0 {
		sheet.WriteString(`<row r="1">`)
		for column, header := range headers {
			if err := writeExcelCell(&sheet, column, 1, header); err != nil {
				return "", fmt.Errorf("encode Excel header %q: %w", header, err)
			}
		}
		sheet.WriteString(`</row>`)
	}
	for rowIndex, row := range rows {
		excelRow := rowIndex + 2
		fmt.Fprintf(&sheet, `<row r="%d">`, excelRow)
		for column, cell := range row {
			if err := writeExcelCell(&sheet, column, excelRow, cell); err != nil {
				return "", fmt.Errorf("encode Excel cell at row %d column %d: %w", excelRow, column+1, err)
			}
		}
		sheet.WriteString(`</row>`)
	}
	sheet.WriteString(`</sheetData></worksheet>`)
	return sheet.String(), nil
}

func writeExcelCell(sheet *strings.Builder, column, row int, value any) error {
	reference := fmt.Sprintf("%s%d", excelColumn(column+1), row)
	if value == nil {
		fmt.Fprintf(sheet, `<c r="%s"/>`, reference)
		return nil
	}
	reflected, err := indirect(reflect.ValueOf(value))
	if err != nil {
		fmt.Fprintf(sheet, `<c r="%s"/>`, reference)
		return nil
	}
	if reflected.IsValid() {
		switch reflected.Kind() {
		case reflect.Bool:
			fmt.Fprintf(sheet, `<c r="%s" t="b"><v>%d</v></c>`, reference, boolToInt(reflected.Bool()))
			return nil
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			fmt.Fprintf(sheet, `<c r="%s"><v>%d</v></c>`, reference, reflected.Int())
			return nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			fmt.Fprintf(sheet, `<c r="%s"><v>%d</v></c>`, reference, reflected.Uint())
			return nil
		case reflect.Float32, reflect.Float64:
			fmt.Fprintf(sheet, `<c r="%s"><v>%s</v></c>`, reference, strconv.FormatFloat(reflected.Float(), 'g', -1, reflected.Type().Bits()))
			return nil
		}
	}
	text, err := exportString(value)
	if err != nil {
		return err
	}
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, []byte(text)); err != nil {
		return err
	}
	fmt.Fprintf(sheet, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, reference, escaped.String())
	return nil
}

func excelColumn(column int) string {
	var result string
	for column > 0 {
		column--
		result = string(rune('A'+column%26)) + result
		column /= 26
	}
	return result
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func writeZipEntry(archive *zip.Writer, name, body string) error {
	entry, err := archive.Create(name)
	if err != nil {
		return fmt.Errorf("create Excel entry %q: %w", name, err)
	}
	if _, err := io.WriteString(entry, body); err != nil {
		return fmt.Errorf("write Excel entry %q: %w", name, err)
	}
	return nil
}

func contains(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}
