package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	// Check if the current request URL path exactly math "/". If it doesn't, use
	// http.NotFound() function to send a 404 response to the client.
	// Importantly, we then return from the handler. If we don't return from the handler
	// would keep executing and also write the "Hello from snippetbox message".
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Write([]byte("Hello from snippetbox"))
}

func snippetView(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display a specific snippet..."))
}

func snippetCreate(w http.ResponseWriter, r *http.Request) {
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

func main() {
	// http.NewServeMux() function is function to initialize new servemux.
	// .HandleFunc is function to register a handler to a URL pattern.
	mux := http.NewServeMux()
	mux.HandleFunc("/", home)
	mux.HandleFunc("/snippet/view", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)

	// use http.ListenAndServe() function to start a new web server
	// we pass in 2 parameters: the TCP network address we listen on (is this case ":4000")
	// and servemux we just created.
	// Note that if we dont specify the mux, the server will use http.DefaultServeMux as defaultmux
	// but using defaultmux is not recommended, because it is GLOBAL VARIABLE
	// if we use the third party package and that package is compromised, they could use DefaultServeMux to
	// expose malicious handler to the web
	// If http.ListenAndServe() returns and error we use log.Fatal() function to log the error message and exit.
	// Note that any error returned by http.ListenAndServe() is always non-nil.
	log.Println("Starting a server on :4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
