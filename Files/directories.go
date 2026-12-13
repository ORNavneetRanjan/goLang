package main

import (
	"log"
	"os"
)

func main3() {

	if err := os.Mkdir("./Files/Downloads", 0755); err != nil {
		log.Fatal(err)
	}

	if err := os.MkdirAll("./Files/Downloads/Scripts", 0755); err != nil {
		log.Fatal(err)
	}

	
	//Removes only and empty directory
	if err := os.Remove("./Files/Downloads/Scripts"); err != nil {
		log.Fatal(err)
	}

	dirs := []string{
			"./Files/Downloads",
			"./Files/Uploads",
			"./Files/Logs",
			"./Files/Temp",
	}

	for _, dir := range dirs {
			if err := os.MkdirAll(dir, 0755); err != nil {
					log.Fatal(err)
			}
	}


	//Removes all including the childresn
	if err := os.Remove("./Files/Downloads/Scripts"); err != nil {
		log.Fatal(err)
	}

}