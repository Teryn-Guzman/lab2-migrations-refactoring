package main

import (
	"log"
	"net/http"

	"github.com/Teryn-Guzman/lab2-terynguzman/internal/routes"
)

func main() {
	log.Println("Starting server on :4000")

	// create a new ServeMux
	mux := http.NewServeMux()

	// register routes on the mux
	mux = routes.SetupRoutes(mux)

	// start server
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}

