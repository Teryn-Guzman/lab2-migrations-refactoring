package routes

import (
	"net/http"

	"github.com/Teryn-Guzman/lab2-terynguzman/internal/handlers"
	"github.com/Teryn-Guzman/lab2-terynguzman/internal/middleware"
)

// SetupRoutes registers all application routes and returns the mux
func SetupRoutes(mux *http.ServeMux) *http.ServeMux {

	mux.Handle(
		"/",
		middleware.LoggingMiddleware(
			middleware.TimingMiddleware(
				http.HandlerFunc(handlers.HomeHandler),
			),
		),
	)

	mux.Handle(
		"/about",
		middleware.LoggingMiddleware(
			http.HandlerFunc(handlers.AboutHandler),
		),
	)

	mux.Handle(
		"/contact",
		middleware.LoggingMiddleware(
			http.HandlerFunc(handlers.ContactHandler),
		),
	)

	mux.Handle(
		"/hobby",
		middleware.LoggingMiddleware(
			http.HandlerFunc(handlers.HobbyHandler),
		),
	)

	return mux
}
