package response

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWriteCSVDownload_HeadersBOMAndContent(t *testing.T) {
	rec := httptest.NewRecorder()

	WriteCSVDownload(rec, "issued-accounts",
		[]string{"A", "B"},
		[][]string{{"1", "2"}, {"3", "4"}},
	)

	assert.Equal(t, "text/csv; charset=utf-8", rec.Header().Get("Content-Type"))
	// The file name includes the download date: issued-accounts-YYYYMMDD.csv.
	cd := rec.Header().Get("Content-Disposition")
	assert.Regexp(t, `^attachment; filename="issued-accounts-\d{8}\.csv"$`, cd)

	body := rec.Body.Bytes()
	assert.Equal(t, []byte{0xEF, 0xBB, 0xBF}, body[:3], "a UTF-8 BOM is expected at the start")

	text := string(body[3:])
	assert.True(t, strings.HasPrefix(text, "A,B\n"), "the first line is the header")
	assert.Contains(t, text, "1,2\n")
	assert.Contains(t, text, "3,4\n")
}
