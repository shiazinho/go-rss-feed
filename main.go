package main

import (
	"os"
	"log"
	"database/sql"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"

	_ "github.com/lib/pq"

	"github.com/shiazinho/go-rss-feed/internal/database"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	err := godotenv.Load()
	if err != nil { log.Fatal("Error loading .env file") }

	port := os.Getenv("PORT")
	if port == "" { log.Fatal("PORT is not found in the enviroment")}

	db := os.Getenv("DB_URL")
	if db == "" { log.Fatal("DB_URL is not found in the enviroment")}

	conn, err := sql.Open("postgres", db)
	if err != nil { log.Fatal("Can't connect to database: ", err) }

	apiCfg := apiConfig{ DB: database.New(conn), }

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

	v1Router.Post("/users", apiCfg.handlerCreateUser)
	v1Router.Get("/users", apiCfg.middlewareAuth(apiCfg.handlerGetUser))

	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	v1Router.Get("/feeds", apiCfg.handlerGetFeeds)
	v1Router.Get("/feeds/user", apiCfg.handlerGetFeedByUserID)

	v1Router.Post("/follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	v1Router.Get("/follows", apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollowsByUserID))
	v1Router.Delete("/follows", apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollow))

	router.Mount("/v1", v1Router)

	srv := &http.Server {
		Handler: router,
		Addr: ":" + port,
	}

	log.Printf("Server starting on port %v", port)
	log.Fatal(srv.ListenAndServe())
}