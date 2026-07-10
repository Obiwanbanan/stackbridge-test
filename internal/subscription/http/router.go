package http

import (
	"net/http"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "stackbridge/docs"
)

func NewRouter(h *Handler) *mux.Router {
	r := mux.NewRouter()
	r.Use(Recover)
	r.Use(Logging)

	r.HandleFunc("/healthz", h.Health).Methods(http.MethodGet)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/subscriptions", h.Create).Methods(http.MethodPost)
	api.HandleFunc("/subscriptions", h.List).Methods(http.MethodGet)
	api.HandleFunc("/subscriptions/summary", h.Summary).Methods(http.MethodGet)
	api.HandleFunc("/subscriptions/{id:[0-9]+}", h.Get).Methods(http.MethodGet)
	api.HandleFunc("/subscriptions/{id:[0-9]+}", h.Update).Methods(http.MethodPut)
	api.HandleFunc("/subscriptions/{id:[0-9]+}", h.Delete).Methods(http.MethodDelete)

	return r
}
