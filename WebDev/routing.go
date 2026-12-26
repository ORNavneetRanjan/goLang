package main

import (
	"log"
	"net/http"
)

func main2() {
	mux := http.NewServeMux()	

	// mux.HandleFunc("/", about)//home)
	// mux.HandleFunc("/about", about)
	// mux.HandleFunc("/contact", contact)


	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}

}

func (app *application) routes() http.Handler {
  mux := http.NewServeMux()

	// staticDir := filepath.Join(".", "WebDev", "public")

	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir(app.publicPath))))
  mux.HandleFunc("/", app.home)
	mux.HandleFunc("/login", app.login)
	mux.HandleFunc("/register", app.register)
	
	mux.HandleFunc("/contact", app.contact)
	mux.HandleFunc("/about", app.about)
  return mux
}
