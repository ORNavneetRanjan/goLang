package main

import (
	"database/sql"
	"example/DataBase/repository"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/golangcollege/sessions"
	_ "github.com/mattn/go-sqlite3"
)

type application struct {
	errorLog *log.Logger
	infoLog		*log.Logger
	userRepo	repository.UserRepository
	templates	string
	tp				*TemplateRenderer
	publicPath	string
	session 	*sessions.Session
}

var secret = []byte("u46IpCV9y5Vlur8YvODJEhgOY8m9JVE4")

func main() {


	db, err := connectToDataBase("user_database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	app := &application{
		errorLog: log.New(os.Stderr, "ERROR\t", log.Ltime | log.LstdFlags | log.Lmicroseconds | log.Lshortfile),
		infoLog: log.New(os.Stdout, "INFO\t", log.Ltime|log.LstdFlags),
		userRepo : repository.NewSQLUserRepository(db),
		templates: "./WebDev/templates",
		publicPath: "./WebDev/public",
	}

	app.session = sessions.New(secret)
	app.session.Lifetime = 24 * time.Hour

	app.tp = NewTemplateRenderer(app.templates, true)

	log.Println("Listening on: 8080")

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}

}

func connectToDataBase(dbName string) (*sql.DB, error){
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}
	fmt.Println("Db connection established")
	return db, nil
}