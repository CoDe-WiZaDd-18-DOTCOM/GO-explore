package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/go-chi/chi"
	"github.com/go-chi/cors"
)

func main(){
	godotenv.Load()
	port:=os.Getenv("PORT")

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://*", "https:*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	router1:=chi.NewRouter()
	router1.Get("/health/{id}",returnResponse)
	router1.Post("/health/post",postResponse)

	router.Mount("/v1",router1)
	router.Use(authMiddleware)

	srv := &http.Server{
		Handler: router,
		Addr: ":"+port,
	}

	log.Println("server started on port:%v",port)
	err := srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(port)
}