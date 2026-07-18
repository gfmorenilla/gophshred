package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("POST /file/upload", fileUpload)
	mux.HandleFunc("GET /file/download/{token}", fileDownload)

	log.Print("starting GophShread server on :4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)

}
