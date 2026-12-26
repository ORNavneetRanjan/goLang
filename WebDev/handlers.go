package main

import (
	"net/http"
)

var htmlTemplate = `
	<!DOCTYPE html>
	<html>
		<head><title>%s</title></head>
		<body>
		%s
		</body>
	</html>
`

func(app *application) home(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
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
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "login.html", nil)	
}
func(app *application) register(w http.ResponseWriter, r *http.Request){
	app.infoLog.Printf("%s %s", r.Method, r.URL.Path)
	app.render(w, "register.html", nil)	
	
}