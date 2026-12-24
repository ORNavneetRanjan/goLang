package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

var p = `
{
"name":"Navneet", "age":23,"phone":"","active":true
}
`

func main4() {
	var cust customer
	enc := json.NewDecoder(strings.NewReader(p))
	if err := enc.Decode(&cust); err != nil {
		log.Fatal(err)
	}
	fmt.Println(cust)
}