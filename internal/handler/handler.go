package handler

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type handlerFunc func(w http.ResponseWriter, r *http.Request) error

func RegisterRoutes(r *chi.Mux) {
	greet := greetHandler{}


	r.Route("/greet", func(r chi.Router) {
		r.Get("/{name}", handler(greet.handleIndex))
	})

}

func handler(h handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			handleError(w, r, err)
		}
	}
}

func handleError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("error during request", slog.String("err", err.Error()))
}
