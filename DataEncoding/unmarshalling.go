package main

import (
	"encoding/json"
	"fmt"
	"log"
)

var payload = `{
	"name":     "Jane",
	"age":      23,
	"phone":    "99310240023",
	"active": true
}
`

func main2() {
	var u user 
	err := json.Unmarshal([]byte(payload), &u)
	if(err != nil){
		log.Fatal(err)
	}
	fmt.Printf("%+v\n",u)
}