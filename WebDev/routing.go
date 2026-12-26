package main

import (
	"log"
	"net/http"

	"github.com/justinas/alice"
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

	defalutMiddleware := alice.New(app.recover, app.logger)
	secureMiddleware := alice.New(app.session.Enable)
	// staticDir := filepath.Join(".", "WebDev", "public")

	mux.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir(app.publicPath))))
  mux.Handle("/", secureMiddleware.ThenFunc(app.home))
	mux.Handle("/login", secureMiddleware.ThenFunc(app.login))
	mux.Handle("/submit", secureMiddleware.Append(app.requiredAUth).ThenFunc(app.submit))
	mux.Handle("/register", secureMiddleware.ThenFunc(app.register))
	
	mux.HandleFunc("/contact", app.contact)
	mux.HandleFunc("/about", app.about)

	// middleware := app.recover(app.logger(app.session.Enable(mux)))
  return defalutMiddleware.Then(mux)	
}
