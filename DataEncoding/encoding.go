package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
)

type customer struct {
	Name     string `json:"name" xml:"name"`
	Age      int    `json:"age" xml:"age"`
	Phone    string `json:"phone" xml:"phone_number"`
	Password string `json:"-" xml:"-"`
	IsActive bool   `json:"active" xml:"active"`
}

func main3() {
	cus := customer{
		Name:     "Navneet",
		Age:      23,
		IsActive: true,
	}

	buf := new(bytes.Buffer)
	enc := json.NewEncoder(buf)
	if err := enc.Encode(&cus); err != nil {
		log.Fatal(err)
	}
	fmt.Println(buf.String())
}