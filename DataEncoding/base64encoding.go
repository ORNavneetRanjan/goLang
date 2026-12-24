package main

import (
	"encoding/base64"
	"fmt"
	"log"
)

func main() {
	data := "Welcome to wonderful world of Go!"

	encoded := base64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println(encoded)

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(decoded))

	rawData := []byte{0xDE, 0xAD, 0xEF, 0xCA}
	binaryCodedToString := base64.StdEncoding.EncodeToString(rawData)	
	fmt.Println(string(binaryCodedToString))

	decoded, err = base64.StdEncoding.DecodeString(binaryCodedToString)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(decoded))
}