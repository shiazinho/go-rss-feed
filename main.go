package main

import (
	"os"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
)

func main() {
	err := godotenv.Load()
	if err != nil { log.Fatal("Error loading .env file") }

	port := os.Getenv("PORT")
	if port == "" { log.Fatal("PORT is not found in the enviroment")}

	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
    	// AllowedOrigins:   []string{"https://foo.com"}, // Use this to allow specific origin hosts
    	AllowedOrigins:   []string{"https://*", "http://*"},
    	// AllowOriginFunc:  func(r *http.Request, origin string) bool { return true },
    	AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    	AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
    	ExposedHeaders:   []string{"Link"},
    	AllowCredentials: false,
    	MaxAge:           300, // Maximum value not ignored by any of major browsers
  	}))

	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness)
	v1Router.Get("/err", handlerError)

	router.Mount("/v1", v1Router)

	srv := &http.Server {
		Handler: router,
		Addr: ":" + port,
	}

	log.Printf("Server starting on port %v", port)
	log.Fatal(srv.ListenAndServe())
}