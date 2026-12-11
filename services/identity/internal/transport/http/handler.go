package http

import (
	"net/http"
)

type appHandler func(w http.ResponseWriter, r *http.Request) error

func NewAppHandler(fn func(w http.ResponseWriter, r *http.Request) error) http.Handler {
	return appHandler(fn)
}

func (fn appHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := fn(w, r); err != nil {
		handleError(w, err)
	}
}
