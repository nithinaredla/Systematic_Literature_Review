package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/xuri/excelize/v2"
	"github.com/go-chi/chi/v5"
	"sympro-backend/internal/db"
)

func ExportProject(w http.ResponseWriter, r *http.Request) {
	projID := chi.URLParam(r, "id")
	cur, err := db.Col("studies").Find(context.Background(), map[string]string{"projectId": projID})
	if err != nil { http.Error(w, "db error", 500); return }
	type row struct {
		ID, Title, Abstract, Decision, AISuggestion, AIReason string
		Confidence float64
	}
	var rows []row
	for cur.Next(context.Background()) {
		var s map[string]interface{}
		cur.Decode(&s)
		rw := row{
			ID: toStr(s["ID"]), Title: toStr(s["title"]), Abstract: toStr(s["abstract"]),
			Decision: toStr(s["decision"]), AISuggestion: toStr(s["aiSuggestion"]), AIReason: toStr(s["aiReason"]),
			Confidence: toFloat(s["aiConfidence"]),
		}
		rows = append(rows, rw)
	}

	f := excelize.NewFile()
	sheet := "Export"
	f.NewSheet(sheet)
	headers := []string{"ID","Title","Abstract","Decision","AISuggestion","AIReason","AIConfidence"}
	for i,h := range headers {
		col := string('A'+i)
		f.SetCellValue(sheet, col+"1", h)
	}
	for i, rr := range rows {
		rowIdx := i+2
		f.SetCellValue(sheet, "A"+strconv.Itoa(rowIdx), rr.ID)
		f.SetCellValue(sheet, "B"+strconv.Itoa(rowIdx), rr.Title)
		f.SetCellValue(sheet, "C"+strconv.Itoa(rowIdx), rr.Abstract)
		f.SetCellValue(sheet, "D"+strconv.Itoa(rowIdx), rr.Decision)
		f.SetCellValue(sheet, "E"+strconv.Itoa(rowIdx), rr.AISuggestion)
		f.SetCellValue(sheet, "F"+strconv.Itoa(rowIdx), rr.AIReason)
		f.SetCellValue(sheet, "G"+strconv.Itoa(rowIdx), rr.Confidence)
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="export.xlsx"`)
	_ = f.Write(w)
}

func toStr(v interface{}) string {
	if v == nil { return "" }
	if s, ok := v.(string); ok { return s }
	return ""
}
func toFloat(v interface{}) float64 {
	if v == nil { return 0 }
	switch t := v.(type) {
	case float64: return t
	case int32: return float64(t)
	case int64: return float64(t)
	default: return 0
	}
}
