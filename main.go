package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Fa3zzz/task_tracker/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	godotenv.Load(".env")

	portString := os.Getenv("PORT")
	if portString == "" {
		log.Fatal("Cannot find the PORT..")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("Couldn't get DB_URL..")
	}

	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal("Couldn't connect to database..")
	}

	err = conn.Ping()
	if err != nil {
		log.Println("Connection successful...")
	}

	router := chi.NewRouter()

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://*", "https://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"*"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	v1Router := chi.NewRouter()

	v1Router.Get("/healthz", handlerHealthz)
	v1Router.Post("/user/register", apiCfg.handlerCreateUser)
	v1Router.Post("/books", apiCfg.middlewareAuth(apiCfg.handlerAddBook))
	v1Router.Get("/books", apiCfg.middlewareAuth(apiCfg.handlerGetBooksOfUser))
	v1Router.Put("/books/{bookID}/progress", apiCfg.middlewareAuth(apiCfg.handlerUpdateCompletion))

	router.Mount("/v1", v1Router)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	log.Printf("Server starting on port: %v", portString)

	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}
