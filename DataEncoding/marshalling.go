package main

import (
	"encoding/json"
	"fmt"
	"log"
)

type user struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Phone    string `json:"phone"`
	IsActive bool   `json:"active"`
}

func main1() {
	jane := user{
		Name:     "Jane",
		Age:      23,
		Phone:    "99310240023",
		IsActive: true,
	}

	byteSlice, err := json.Marshal(jane)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(byteSlice))

	User := user{
		Name:     "Jane",
		Age:      23,
		Phone:    "99310240023",
		IsActive: true,
	}

	byteSlice, err = json.MarshalIndent(User, "", " ")
	fmt.Println(string(byteSlice))
}