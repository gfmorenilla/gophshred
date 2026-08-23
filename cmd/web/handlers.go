package main

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gfmorenilla/gophshred/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "GophShred")

	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/home.tmpl",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {

		app.serverError(w, r, err)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {

		app.serverError(w, r, err)
	}
}

func (app *application) fileUpload(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Simulacion: Archivo recibido y guardado temporalmente"))
}

func (app *application) fileDownload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	if token == "" {
		http.NotFound(w, r)
		return
	}
	file, err := app.files.Get(token)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			http.NotFound(w, r)
		} else {
			app.serverError(w, r, err)
		}
		return
	}

	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/download.tmpl",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	err = ts.ExecuteTemplate(w, "base", file)
	if err != nil {
		app.serverError(w, r, err)
	}
}
func (app *application) fileCreatePost(w http.ResponseWriter, r *http.Request) {

	token := "nuevo_token_2026"
	file_Name := "archivo124"
	file_Path := "./ui/static/archivo_prueba.txt"
	expires := 7
	autodestroy := true

	_, err := app.files.Insert(token, file_Name, file_Path, expires, autodestroy)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/file/download/%s", token), http.StatusSeeOther)
}
