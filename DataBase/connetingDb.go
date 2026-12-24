package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var schema = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	hashed_password BLOB NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)
`
type User struct{
	Id							int 		`json:"id"`
	Name						string	`json:"name"`
	Email						string	`json:"email"`
	Hashed_password []byte	`json:"-"`
	Created_at 			time.Time `json:"created_at"`
}


func connectDb() *sql.DB{
	dbName := "data.db"

	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Db connection established")

	res, err := db.Exec(schema)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("table was created")
	if insert, err := res.LastInsertId(); err != nil {
		log.Fatal(err)
	}else{
		fmt.Println("Insertion ID: ",insert)
	}

	if insert, err := res.RowsAffected(); err != nil {
		log.Fatal(err)
	}else{
		fmt.Println("Rows affected : ",insert)
	}


	// defer func(){
	// 	fmt.Println("Closing the database connection")
	// 	if err := db.Close(); err != nil {
	// 		log.Fatal("Error closing the DB connection", err)
	// 	}
	// }()
	
	return db

}