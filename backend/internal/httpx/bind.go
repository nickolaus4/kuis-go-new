package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// MaxJSONBodyBytes adalah batas ukuran body JSON (1 MiB).
const MaxJSONBodyBytes int64 = 1 << 20

var registerOnce sync.Once

// setupValidator membuat nama field di pesan validasi memakai tag json (snake_case).
func setupValidator() {
	registerOnce.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			v.RegisterTagNameFunc(func(f reflect.StructField) string {
				name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return ""
				}
				if name == "" {
					return f.Name
				}
				return name
			})
		}
	})
}

// BindJSON membaca body JSON ke dst dengan aturan ketat:
//   - batas 1 MiB (lebih besar → 413 PAYLOAD_TOO_LARGE)
//   - field tak dikenal / JSON rusak / body kosong → 400 BAD_REQUEST
//   - validasi tag `binding:"..."` gagal → 422 VALIDATION_ERROR dengan details per field
//
// Mengembalikan *AppError atau nil.
func BindJSON(c *gin.Context, dst any) error {
	setupValidator()

	body := http.MaxBytesReader(c.Writer, c.Request.Body, MaxJSONBodyBytes)
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	// Tolak data tambahan setelah objek JSON pertama.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return payloadTooLarge()
		}
		return BadRequest("Body harus berisi tepat satu objek JSON.")
	}

	if err := binding.Validator.ValidateStruct(dst); err != nil {
		return validationError(err)
	}
	return nil
}

func payloadTooLarge() *AppError {
	return NewError(http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Ukuran data melebihi batas yang diizinkan.")
}

func decodeError(err error) *AppError {
	var (
		maxErr    *http.MaxBytesError
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
	)
	switch {
	case errors.As(err, &maxErr):
		return payloadTooLarge()
	case errors.Is(err, io.EOF):
		return BadRequest("Body permintaan kosong.")
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return BadRequest("Format JSON tidak valid.")
	case errors.As(err, &typeErr):
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return BadRequest(fmt.Sprintf("Tipe data untuk field %q tidak sesuai.", field))
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		name := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return BadRequest(fmt.Sprintf("Field %s tidak dikenal.", name))
	default:
		return BadRequest("")
	}
}

func validationError(err error) *AppError {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return BadRequest("")
	}
	details := make([]FieldError, 0, len(verrs))
	for _, fe := range verrs {
		details = append(details, FieldError{Field: fe.Field(), Message: messageFor(fe)})
	}
	return Validation(details...)
}

// messageFor menerjemahkan tag validator ke pesan Bahasa Indonesia.
func messageFor(fe validator.FieldError) string {
	param := fe.Param()
	isText := fe.Kind() == reflect.String
	isList := fe.Kind() == reflect.Slice || fe.Kind() == reflect.Array || fe.Kind() == reflect.Map

	switch fe.Tag() {
	case "required", "required_if", "required_unless", "required_with", "required_without":
		return "wajib diisi"
	case "email":
		return "format email tidak valid"
	case "min":
		switch {
		case isText:
			return fmt.Sprintf("minimal %s karakter", param)
		case isList:
			return fmt.Sprintf("minimal %s item", param)
		default:
			return fmt.Sprintf("minimal %s", param)
		}
	case "max":
		switch {
		case isText:
			return fmt.Sprintf("maksimal %s karakter", param)
		case isList:
			return fmt.Sprintf("maksimal %s item", param)
		default:
			return fmt.Sprintf("maksimal %s", param)
		}
	case "len":
		if isText {
			return fmt.Sprintf("harus tepat %s karakter", param)
		}
		return fmt.Sprintf("harus berjumlah %s", param)
	case "gte":
		return fmt.Sprintf("minimal %s", param)
	case "lte":
		return fmt.Sprintf("maksimal %s", param)
	case "gt":
		return fmt.Sprintf("harus lebih dari %s", param)
	case "lt":
		return fmt.Sprintf("harus kurang dari %s", param)
	case "oneof":
		return fmt.Sprintf("nilai tidak valid (pilihan: %s)", strings.ReplaceAll(param, " ", ", "))
	case "uuid", "uuid4", "uuid_rfc4122":
		return "format UUID tidak valid"
	case "url", "http_url":
		return "format URL tidak valid"
	case "eqfield":
		return fmt.Sprintf("harus sama dengan %s", param)
	default:
		return "tidak valid"
	}
}
