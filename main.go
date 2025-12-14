package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Snippetbox"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a specific snippet..."))
}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a specific snippet..."))
}

func main() {
	// http.NewServeMux() function is function to initialize new servemux
	// .HandleFunc is function to register a handler to a URL pattern
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/snippet/view", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)

	// use http.ListenAndServe() function to start a new web server
	// we pass in 2 parameters: the TCP network address we listen on (is this case ":4000")
	// and servemux we just created.
	// If http.ListenAndServe() returns and error we use log.Fatal() function to log the error message and exit
	// Note that any error returned by http.ListenAndServe() is always non-nil
	log.Println("Starting a server on :4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
