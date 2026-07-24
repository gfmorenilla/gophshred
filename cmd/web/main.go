package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
)

type application struct {
	logger *slog.Logger
}

func main() {

	addr := flag.String("addr", ":4000", "HTTP network address")

	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	app := &application{
		logger: logger,
	}

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("POST /file/upload", app.fileUpload)
	mux.HandleFunc("GET /file/download/{token}", app.fileDownload)

	//Método Info para enseñar el Log de empezando servidor
	logger.Info("starting GophShred server", "addr", *addr)

	err := http.ListenAndServe(*addr, mux)

	//También hacemos el cambio del log por el logger en la parte del error que pueda devolver el ListenAndServe
	logger.Error(err.Error())
	os.Exit(1)

}
