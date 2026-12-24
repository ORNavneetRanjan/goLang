package main

import (
	"context"
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func createUserWithPrepare(db *sql.DB, name, email , password string)(int64, error){
	query, err := db.Prepare(`INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if(err != nil){
		return 0, err
	}
	defer query.Close()
	
	hashedPassword, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, err
	}

	
	res, err := query.Exec(name, email, hashedPassword)
	if err != nil {
		return 0, err		
	}
	id, err := res.LastInsertId()
	rowsAffected, err := res.RowsAffected()
	fmt.Printf("Last InsertId:%d Rows Affected:%d\n", id, rowsAffected)
	return id, nil
}


func createUserWithPrepareAndContext(context context.Context,db *sql.DB, name, email , password string)(int64, error){
	query, err := db.Prepare(`INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if(err != nil){
		return 0, err
	}
	defer query.Close()
	
	hashedPassword, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
	)
	if err != nil {
		return 0, err
	}
	
	res, err := query.ExecContext(context, name, email, hashedPassword)
	if err != nil {
		return 0, err		
	}
	id, err := res.LastInsertId()
	rowsAffected, err := res.RowsAffected()
	fmt.Printf("Last InsertId:%d Rows Affected:%d\n", id, rowsAffected)
	return id, nil
}
