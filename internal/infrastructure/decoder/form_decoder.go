package decoder

import (
	com "template-service/internal/constants/technical"
	"template-service/internal/constants/technical/system/message"
	msg "template-service/internal/constants/technical/validate"
	"template-service/internal/infrastructure/logger"
	"strconv"
	"strings"

	"github.com/go-playground/form"
	"github.com/google/uuid"
)

type FormDecoder struct {
	form *form.Decoder
	log  *logger.Logger
}

func NewFormDecoder(form *form.Decoder, logg *logger.Logger) *FormDecoder {
	form.SetTagName("form")
	registerIntSlice(form, logg)
	registerUUID(form)
	return &FormDecoder{
		form: form,
		log:  logg,
	}
}

func registerIntSlice(dec *form.Decoder, logg *logger.Logger) {
	dec.RegisterCustomTypeFunc(
		func(values []string) (interface{}, error) {
			logg.AppInfo(msg.FormDecoderIntSliceParse, com.Value, values)

			if len(values) == 0 || values[0] == "" {
				logg.AppInfo(msg.FormDecoderIntSliceEmpty)
				return []int(nil), nil
			}

			parts := strings.Split(values[0], ",")
			res := make([]int, 0, len(parts))

			for _, p := range parts {
				p = strings.TrimSpace(p)

				v, err := strconv.Atoi(p)
				if err != nil {
					logg.AppError(message.FormDecoderIntSliceConvertError, err, com.Value, p)
					return nil, err
				}

				res = append(res, v)
			}

			logg.AppInfo(msg.FormDecoderIntSliceParseResult, com.Result, res)
			return res, nil
		},
		[]int{},
	)
}

func registerUUID(dec *form.Decoder) {
	dec.RegisterCustomTypeFunc(
		func(values []string) (interface{}, error) {
			if len(values) == 0 || values[0] == "" {
				return uuid.Nil, nil
			}

			id, err := uuid.Parse(values[0])
			if err != nil {
				return nil, err
			}

			return id, nil
		},
		uuid.UUID{},
	)
}
