package response

import (
	com "template-service/internal/constants/technical"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	"template-service/internal/infrastructure/integration/inbound/http/dto"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// WriteCSVDownload streams a CSV file as an attachment named "<prefix>-YYYYMMDD.csv":
// it sets the headers, writes a UTF-8 BOM and serializes the rows via encoding/csv.
// The date is computed at download time — name construction is centralized here
// so that handlers don't depend on time/fmt.
func WriteCSVDownload(w http.ResponseWriter, prefix string, header []string, rows [][]string) {
	filename := fmt.Sprintf("%s-%s.csv", prefix, time.Now().Format(com.DateLayoutCompact))

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.WriteHeader(http.StatusOK)

	_, _ = w.Write([]byte(com.UTF8BOM))

	cw := csv.NewWriter(w)
	if len(header) > 0 {
		_ = cw.Write(header)
	}
	for _, row := range rows {
		_ = cw.Write(row)
	}
	cw.Flush()
}

// WriteErrorResponse builds the standard JSON error response.
// This is a low-level function used by all error handlers.
func WriteErrorResponse(writer http.ResponseWriter, err *dto.AppError) {

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(err.Code)

	_ = json.NewEncoder(writer).Encode(dto.ErrorResponse{
		Success: false,
		Error:   *err,
	})

}

// WriteSuccessResponse builds the standard JSON response for a successful request.
// It sets the HTTP status, the Content-Type header and serializes the data to JSON.
func WriteSuccessResponse(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(dto.SuccessResponse{
		Success: true,
		Data:    data,
	})
}

// WriteError is the universal error-handling entry point.
// It takes any error, determines its concrete type,
// extracts the error code (if it is an AppError) and builds the proper JSON response.
func WriteError(w http.ResponseWriter, err error) {
	var appErr *dto.AppError
	if errors.As(err, &appErr) {
		WriteErrorResponse(w, appErr)
		return
	}

	WriteErrorResponse(w, EmitError(systemenums.SystemUnknown))
}
