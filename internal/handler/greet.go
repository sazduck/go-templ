package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sazduck/go-templ/internal/view/greet"
)

type greetHandler struct{}

func (h greetHandler) handleIndex(w http.ResponseWriter, r *http.Request) error {
	name := chi.URLParam(r, "name")
	return greet.Index(greet.IndexProps{Name: name}).Render(r.Context(), w)
}
