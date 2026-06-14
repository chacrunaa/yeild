package decoder

import (
	"net/http"
	"net/url"
	"reflect"

	"github.com/google/uuid"
)

var (
	uuidPtrType   = reflect.TypeOf((*uuid.UUID)(nil))
	stringPtrType = reflect.TypeOf((*string)(nil))
)

func nilAbsentPointers(v reflect.Value, queryParams url.Values) {
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		if f.Kind() != reflect.Pointer || !f.CanSet() {
			continue
		}
		tag := t.Field(i).Tag.Get("form")
		if tag == "" || tag == "-" {
			continue
		}
		if _, present := queryParams[tag]; !present {
			f.Set(reflect.Zero(f.Type()))
		}
	}
}

func (d *FormDecoder) DecodeQuery(r *http.Request, dst any) error {
	if err := d.form.Decode(dst, r.URL.Query()); err != nil {
		return err
	}

	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return nil
	}

	queryParams := r.URL.Query()

	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)

		if f.Kind() == reflect.Struct && f.CanAddr() {
			_ = d.form.Decode(f.Addr().Interface(), queryParams)
			continue
		}

		if f.Kind() == reflect.Pointer && f.Type().Elem().Kind() == reflect.Struct {
			tag := v.Type().Field(i).Tag.Get("form")
			if tag != "" && tag != "-" {
				if _, present := queryParams[tag]; !present {
					continue
				}
			}
			if f.IsNil() && f.CanSet() {
				f.Set(reflect.New(f.Type().Elem()))
			}
			if !f.IsNil() && f.Elem().CanAddr() {
				_ = d.form.Decode(f.Interface(), queryParams)
			}
		}
	}

	nilAbsentPointers(v, queryParams)

	return nil
}
