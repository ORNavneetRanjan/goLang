package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func main0() {
	db := connectDb()
	// id, err := createUser(db, "Navneet", "Navneet@gmail.com", "myPassword123")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// id, err = createUser(db, "Ranjan", "Ranjan@gmail.com", "myPassword123")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// id, err = createUser(db, "Kumar", "Kumar@gmail.com", "myPassword123")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// id, err = createUser(db, "Shubham", "Shubham@gmail.com", "myPassword123")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// fmt.Println(id)
	user, err := GetUserByEmail(db, "email@gmail.com")
	if(err != nil){
		log.Fatal(err)
	}

	bs, _ := json.MarshalIndent(user, "", " ")
	
	fmt.Println(string(bs))
	users, _ := GetUser(db)
	bs, _ = json.MarshalIndent(users, "", " ")
	
	fmt.Println(string(bs))

	// id, err := createUserWithPrepare(db, "Shaurav", "Shaurav@gmail.com", "myPassword123")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	id, err := createUserWithPrepareAndContext(context.Background(),db, "Mudri", "Mudri@gmail.com", "myPassword123")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id)
	
}

func createUser(db *sql.DB, name, email , password string)(int64, error){
	query := `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`

	hashedPassword, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, err
	}

	
	res, err := db.Exec(query, name, email, hashedPassword)
	if err != nil {
		return 0, err		
	}
	id, err := res.LastInsertId()
	rowsAffected, err := res.RowsAffected()
	fmt.Printf("Last InsertId:%d Rows Affected:%d\n", id, rowsAffected)
	return id, nil
}

func GetUserByEmail(db *sql.DB, email string) (*User, error){
	query := "SELECT * FROM users WHERE EMAIL = ?"

	row := db.QueryRow(query, email)
	var user User
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Hashed_password, &user.Created_at)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func GetUser(db *sql.DB) ([]User, error){
	query := "SELECT * FROM users"

	row, err := db.Query(query)
	if (err != nil) {
		return nil, err
	} 
	defer row.Close()

	var users []User
	if err := row.Err(); err != nil{
		return nil, err
	}

	for row.Next() {
		var user User
		if err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Hashed_password, &user.Created_at); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

