package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"snippetbox.lilbossx.net/internal/models"
	"snippetbox.lilbossx.net/internal/validator"
)

type snippetCreateForm struct {
	Title   string `form:"title"`
	Content string `form:"content"`
	Expires int    `form:"expires"`
	// FieldErrors map[string]string
	validator.Validator `form:"-"`
}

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
	// id, err := strconv.Atoi(r.URL.Query().Get("id"))
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.Atoi(params.ByName("id"))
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
	data := app.newTemplateData(r)
	data.Form = snippetCreateForm{
		Expires: 365,
	}

	app.render(w, http.StatusOK, "create.tmpl.html", data)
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

	//	err := r.ParseForm()
	//	if err != nil {
	//		app.clientError(w, http.StatusBadRequest)
	//		return
	//	}
	//
	var form snippetCreateForm

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}
	//	expires, err := strconv.Atoi(r.PostForm.Get("expires"))
	//	if err != nil {
	//		app.clientError(w, http.StatusBadRequest)
	//		return
	//	}
	//
	//	form := snippetCreateForm{
	//		Title:   r.PostForm.Get("title"),
	//		Content: r.PostForm.Get("content"),
	//		Expires: expires,
	//		// FieldErrors: map[string]string{},
	//	}
	//	if strings.TrimSpace(form.Title) == "" {
	//		form.FieldErrors["title"] = "This field cannot be blank"
	//	} else if utf8.RuneCountInString(form.Title) > 100 {
	//		form.FieldErrors["title"] = "This field cannot be more than 100 characters long"
	//	}
	//
	//	if strings.TrimSpace(form.Content) == "" {
	//		form.FieldErrors["content"] = "This field cannot be blank"
	//	}
	//
	//	if expires != 1 && expires != 7 && expires != 365 {
	//		form.FieldErrors["expires"] = "This field must equal 1, 7 or 365"
	//	}
	//
	//	if len(form.FieldErrors) > 0 {
	//		fmt.Fprint(w, form.FieldErrors)
	//		return
	//	}

	form.CheckField(validator.NotBlank(form.Title), "title", "This field cannot be blank")
	form.CheckField(validator.MaxChars(form.Title, 100), "title", "This field cannot be more than 100 characters long")
	form.CheckField(validator.NotBlank(form.Content), "content", "This field cannot be blank")
	form.CheckField(validator.PermittedInt(form.Expires, 1, 7, 365), "expires", "This field must equal 1, 7 or 365")
	if !form.Valid() {
		data := app.newTemplateData(r)
		data.Form = form
		app.render(w, http.StatusUnprocessableEntity, "create.tmpl.html", data)
		return
	}

	id, err := app.snippets.Insert(form.Title, form.Content, form.Expires)
	if err != nil {
		app.serverError(w, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}
