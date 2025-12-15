package main

import (
	"flag"
	"log"
	"net/http"
	"os"
)

type application struct {
	errorLog *log.Logger
	infoLog  *log.Logger
}

func main() {
	addr := flag.String("addr", ":4000", "HTTP Network Address")

	flag.Parse()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stdout, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	app := &application{
		errorLog: errorLog,
		infoLog:  infoLog,
	}

	// http.NewServeMux() function is function to initialize new servemux.
	// .HandleFunc is function to register a handler to a URL pattern.
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))

	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/snippet/view", app.snippetView)
	mux.HandleFunc("/snippet/create", app.snippetCreate)

	srv := &http.Server{
		Addr:     *addr,
		ErrorLog: errorLog,
		Handler:  mux,
	}

	// use http.ListenAndServe() function to start a new web server
	// we pass in 2 parameters: the TCP network address we listen on (is this case ":4000")
	// and servemux we just created.
	// Note that if we dont specify the mux, the server will use http.DefaultServeMux as defaultmux
	// but using defaultmux is not recommended, because it is GLOBAL VARIABLE
	// if we use the third party package and that package is compromised, they could use DefaultServeMux to
	// expose malicious handler to the web
	// If http.ListenAndServe() returns and error we use log.Fatal() function to log the error message and exit.
	// Note that any error returned by http.ListenAndServe() is always non-nil.
	infoLog.Printf("Starting a server on %s", *addr)
	// err := http.ListenAndServe(*addr, mux)
	err := srv.ListenAndServe()
	errorLog.Fatal(err)
}
