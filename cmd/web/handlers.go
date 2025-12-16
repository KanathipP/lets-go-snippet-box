package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"snippetbox.lilbossx.net/internal/models"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	// Check if the current request URL path exactly math "/". If it doesn't, use
	// http.NotFound() function to send a 404 response to the client.
	// Importantly, we then return from the handler. If we don't return from the handler
	// would keep executing and also write the "Hello from snippetbox message".
	//	if r.URL.Path != "/" {
	//		app.notFound(w)
	//		return
	//	}
	// removed because we checked on the router

	snippets, err := app.snippets.Latest()
	if err != nil {
		app.serverError(w, err)
		return
	}

	//	for _, snippet := range snippets {
	//		fmt.Fprintf(w, "%+v\n", snippet)
	//	}
	//	files := []string{
	//		"./ui/html/base.tmpl.html",
	//		"./ui/html/partials/nav.tmpl.html",
	//		"./ui/html/pages/home.tmpl.html",
	//	}
	//
	//	ts, err := template.ParseFiles(files...)
	//	if err != nil {
	//		app.serverError(w, err)
	//		return
	//	}

	data := app.newTemplateData(r)
	data.Snippets = snippets

	app.render(w, http.StatusOK, "home.tmpl.html", data)
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	// Extract the value of the id parameter from the query string and try to
	// convert it to an integer using strconv.Atoi() function. If it can't be converted
	// to integer, or the value is less than 1, we return 404 page not found response
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1 {
		app.notFound(w)
		return
	}

	snippet, err := app.snippets.Get(id)
	if err != nil {
		if errors.Is(err, models.ErrNoRecord) {
			app.notFound(w)
		} else {
			app.serverError(w, err)
		}
	}

	//	files := []string{
	//		"./ui/html/base.tmpl.html",
	//		"./ui/html/partials/nav.tmpl.html",
	//		"./ui/html/pages/view.tmpl.html",
	//	}
	//
	//	ts, err := template.ParseFiles(files...)
	//	if err != nil {
	//		app.serverError(w, err)
	//		return
	//	}
	//
	data := app.newTemplateData(r)
	data.Snippet = snippet

	app.render(w, http.StatusOK, "view.tmpl.html", data)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display the form for creating a new snippet..."))
}

func (app *application) snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	// use r.Method to check whether the request is POST or not
	//	if r.Method != "POST" {
	//		// If it is not we use w.WriteHeader() method to send 405 status code
	//		// and the w.Write() method to write "Method Not Allowed" response body
	//		// We then return from the function to that subsequent code is not executed
	//		// use w.Header().Set() function to define a self customized header.
	//		w.Header().Set("Allow", "POST")
	//		// w.WriteHeader(405)
	//		// w.Write([]byte("Method Not Allowed"))
	//
	//		// Use http.Error() will give us both status code and error message.
	//		// http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	//		app.clientError(w, http.StatusMethodNotAllowed)
	//		return
	//	}
	//	removed because we have checked on router

	title := "O snail"
	content := "O snail\nClimb Mount Fuji,\nBut slowly, slowly!\n\n– Kobayashi Issa"
	expires := 7

	id, err := app.snippets.Insert(title, content, expires)
	if err != nil {
		app.serverError(w, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/snippet/view?id=%d", id), http.StatusSeeOther)
}
