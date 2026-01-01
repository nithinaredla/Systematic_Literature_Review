package utils

import (
	"io"

	"github.com/xuri/excelize/v2"
)

func ParseExcel(r io.Reader) ([]map[string]string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, err
	}
	sheet := f.GetSheetName(0)
	rows, _ := f.GetRows(sheet)
	header := rows[0]

	var result []map[string]string
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		item := map[string]string{}
		for j, h := range header {
			if j < len(row) {
				item[h] = row[j]
			}
		}
		result = append(result, item)
	}
	return result, nil
}
