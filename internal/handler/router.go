package handler

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "github.com/vacmannnn/kinosearch/docs"
)

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", handler.metrics)
	mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)
	mux.HandleFunc("GET /secret-last-comic", handler.secretLastComic)
	mux.HandleFunc("GET /", handler.getMovie)
	return handler.observeRequests(mux)
}
