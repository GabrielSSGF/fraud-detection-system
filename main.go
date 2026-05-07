package main

import (
	"log"
	"net/http"

	apphttp "github.com/GabrielSSGF/fraud-detection-system/internal/http"
)

func main() {
	router := apphttp.NewRouter()

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	log.Println("api running on :8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
