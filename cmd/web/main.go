package main

import (
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"github.com/gfmorenilla/gophshred/internal/models"
	_ "github.com/go-sql-driver/mysql"
)

type application struct {
	logger *slog.Logger
	files  *models.FileModel
}

func main() {

	addr := flag.String("addr", ":4000", "HTTP network address")

	// dsn la conexion con la base de datos
	dsn := flag.String("dsn", "web:pass@/gophshred?parseTime=true", "MySQL data source name")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := openDB(*dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	defer db.Close()

	app := &application{
		logger: logger,
		files:  &models.FileModel{DB: db},
	}

	//Método Info para enseñar el Log de empezando servidor
	logger.Info("starting GophShred server", "addr", *addr)

	//Llamamos al nuevo método que es donde están todas las rutas y se lo pasamos al ListenAndServe
	// Como la variable ya está declarada arriba lo que hacemos es cambiar el := por el =
	err = http.ListenAndServe(*addr, app.routes())

	//También hacemos el cambio del log por el logger en la parte del error que pueda devolver el ListenAndServe
	logger.Error(err.Error())
	os.Exit(1)

}

// La funcion que usa el sql.Open()
func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
