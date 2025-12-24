package main

import (
	"log"
	"net/http"

	"github.com/lazaaro01/file-upload-lambda/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/upload", handler.Upload)

	handlerWithCORS := handler.EnableCORS(mux)

	log.Println("Servidor rodando na porta :8080")
	log.Fatal(http.ListenAndServe(":8080", handlerWithCORS))
}