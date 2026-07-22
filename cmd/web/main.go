package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {

	addr := flag.String("addr", ":4000", "HTTP network address")

	flag.Parse()

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("POST /file/upload", fileUpload)
	mux.HandleFunc("GET /file/download/{token}", fileDownload)

	log.Printf("starting GophShred server on %s", *addr)

	err := http.ListenAndServe(*addr, mux)
	log.Fatal(err)

}
