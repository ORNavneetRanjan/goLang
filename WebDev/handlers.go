package main

import (
	"net/http"
)

func(app *application) home(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.infoLog.Printf("Session data: %s", app.session.GetString(r, "userId"))
	app.render(w, "index.html", nil)
}
func(app *application) about(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "about.html", nil)		
}
func(app *application) contact(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "contact.html", nil)	
	
}

func(app *application) login(w http.ResponseWriter, r *http.Request){
	//app.session.Put(r, "userId", "Navneet")
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusInternalServerError)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		app.infoLog.Printf("Logged in with email %s, password %s\n", email, password)
	}
	
	app.render(w, "login.html", nil)	
}
func(app *application) register(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "register.html", nil)	
	
}

func(app *application) submit(w http.ResponseWriter, r *http.Request){
	app.session.Put(r, "userId", "Navneet")
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "submit.html", nil)	
}