package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
)

var (
	ErrInvalidContentType = errors.New("invalid content type")
	ErrInvalidRequest     = errors.New("invalid request")
)

type BadRequestError struct {
	Message string
}

func (e BadRequestError) Error() string {
	return e.Message
}

func writeJSON(w http.ResponseWriter, data any, statusCode int) error {
	body, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("marshal data to json: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if _, err := w.Write([]byte(body)); err != nil {
		log.Printf("write body: %v", err)
	}
	return nil
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return ErrInvalidContentType
	}

	if err := decoder.Decode(value); err != nil {
		return BadRequestError{
			Message: fmt.Sprintf("decode value: %v", err),
		}
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return BadRequestError{
				Message: "multiply json data",
			}
		}

		return BadRequestError{
			Message: "unexpected data after json",
		}
	}
	return nil
}
