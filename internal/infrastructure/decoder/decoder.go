package decoder

import "net/http"

type Decoder interface {
	DecodeQuery(r *http.Request, dst any) error
	DecodeJSON(r *http.Request, dst any) error
}
