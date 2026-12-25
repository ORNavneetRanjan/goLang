package main

import (
	"database/sql"
	"example/DataBase/repository"
	"fmt"
	"log"
)

func main() {
	dbName := "users_profile.db"

	db, err := connectToDataBase(dbName)
	checkErr(err)
	
	repo := repository.NewSQLUserRepository(db)

	user, err := repo.InsertUserProfile("User from Repo", "user@gmail.com","password", "www.user.com")
	checkErr(err)

	fmt.Println("user: ", user)
	printUser(repo)
}

func printUser(repo repository.UserRepository){
	users, err := repo.GetUser()
	checkErr(err)
	for _, user := range users{
		fmt.Printf("%+v\n", user)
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

func checkErr(err error){
	if err != nil {
		log.Fatal(err)
	}
}
