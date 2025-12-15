package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	// Check if the current request URL path exactly math "/". If it doesn't, use
	// http.NotFound() function to send a 404 response to the client.
	// Importantly, we then return from the handler. If we don't return from the handler
	// would keep executing and also write the "Hello from snippetbox message".
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	files := []string{
		"./ui/html/base.tmpl.html",
		"./ui/html/pages/home.tmpl.html",
		"./ui/html/partials/nav.tmpl.html",
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.errorLog.Println(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.errorLog.Println(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	// Extract the value of the id parameter from the query string and try to
	// convert it to an integer using strconv.Atoi() function. If it can't be converted
	// to integer, or the value is less than 1, we return 404 page not found response
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Display a specific snippet with id %d ...", id)
}

func (app *application) snippetCreate(w http.ResponseWriter, r *http.Request) {
	// use r.Method to check whether the request is POST or not
	if r.Method != "POST" {
		// If it is not we use w.WriteHeader() method to send 405 status code
		// and the w.Write() method to write "Method Not Allowed" response body
		// We then return from the function to that subsequent code is not executed
		// use w.Header().Set() function to define a self customized header.
		w.Header().Set("Allow", "POST")
		// w.WriteHeader(405)
		// w.Write([]byte("Method Not Allowed"))

		// Use http.Error() will give us both status code and error message.
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Create a specific snippet..."))
}
