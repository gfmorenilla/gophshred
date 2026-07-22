package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	// 1. Definimos el flag para el puerto (Página 72)
	// Nombre del flag: "addr", Valor por defecto: ":4000", Descripción para la ayuda
	addr := flag.String("addr", ":4000", "HTTP network address")

	// 2. Leemos la consola para capturar lo que ponga el usuario (Página 72)
	flag.Parse()

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("POST /file/upload", fileUpload)
	mux.HandleFunc("GET /file/download/{token}", fileDownload)

	// 3. Imprimimos el puerto abriendo la caja con el asterisco *addr (Página 72)
	log.Printf("starting GophShred server on %s", *addr)

	// 4. Arrancamos el servidor usando el valor del puntero *addr (Página 72)
	err := http.ListenAndServe(*addr, mux)
	log.Fatal(err)

}
