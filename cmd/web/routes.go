package main

import (
	"net/http"

	"github.com/mattix1710/budget-sync/assets"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServerFS(assets.StaticFiles)
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /", app.home)

	return app.logRequest(app.recoverPanic(app.securityHeaders(mux)))
}
