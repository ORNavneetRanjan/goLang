package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var UserSchema = `
CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	hashed_password BLOB NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)
`
type user struct{
	Id							int 		`json:"id"`
	Name						string	`json:"name"`
	Email						string	`json:"email"`
	Hashed_password []byte	`json:"-"`
	Created_at 			time.Time `json:"created_at"`
	Profile					Profile		`json:"profile"`
}


var ProfileSchema = `
CREATE TABLE IF NOT EXISTS PROFILE (
	user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	avatar TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)
`
type Profile struct{
	UserId							int 		`json:"id"`
	Avatar						string	`json:"name"`
	Created_at 			time.Time `json:"created_at"`
}


func main2(){
	dbName := "users_profile.db"

	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Db connection established")

	createTable(db, UserSchema)
	createTable(db, ProfileSchema)
	

	res, err := insertUserProfile(context.Background(), db, "Ranjan", "Ranjan@gmail.com", "myPassword", "www.google.com/")
	if (err != nil){
		log.Fatal(err)
	}
	fmt.Println(res)

	u , err := getUserProfileByEmail(db, "Navneet@gmail.com")

	bc , err := json.MarshalIndent(u, "", " ")
	fmt.Println(string(bc))

	defer func(){
		fmt.Println("Closing the database connection")
		if err := db.Close(); err != nil {
			log.Fatal("Error closing the DB connection", err)
		}
	}()
	
}

func createTable(db *sql.DB, query string){
	_, err := db.Exec(query)
	if(err != nil){
		log.Fatal(err)
	}
}

func insertUserProfile(context context.Context, db *sql.DB, name, email, password, avatar string) (int64, error) {
	tx, err := db.BeginTx(context, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	userSt , err := tx.PrepareContext(context, `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer userSt.Close()
	hashed_password, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := userSt.ExecContext(context, name, email, hashed_password)
	if(err != nil){
		return 0, err
	}

	userId, err := res.LastInsertId()
	if(err != nil){
		return 0, err
	}

	profileSt, err := tx.PrepareContext(context, `INSERT INTO PROFILE (user_id, avatar) VALUES (?, ?)`)
	if(err != nil){
		txErr := tx.Rollback()
		if(txErr != nil) {
			return 0, err
		}
		return 0, err
	}

	defer profileSt.Close()

	res,err = profileSt.ExecContext(context, userId, avatar)
	if(err != nil){
		txErr := tx.Rollback()
		if(txErr != nil) {
			return 0, err
		}
		return 0, err
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func getUserProfileByEmail(db *sql.DB, email string) (*user, error) {
    query := `
        SELECT 
            u.id, u.name, u.email, u.hashed_password, u.created_at,
            p.user_id, p.avatar, p.created_at
        FROM users u
        INNER JOIN PROFILE p ON u.id = p.user_id
        WHERE u.email = ?
    `

    res := db.QueryRowContext(context.Background(), query, email)

    var u user

    err := res.Scan(
        &u.Id,
        &u.Name,
        &u.Email,
        &u.Hashed_password,
        &u.Created_at,
        &u.Profile.UserId,
        &u.Profile.Avatar,
        &u.Profile.Created_at,
    )

    if err != nil {
        return nil, err
    }

    return &u, nil
}