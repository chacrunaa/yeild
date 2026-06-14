package decoder

import (
	"encoding/json"
	"net/http"
)

func (d *FormDecoder) DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	return dec.Decode(dst)
}
