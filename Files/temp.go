package main

import (
	"fmt"
	"log"
	"os"
)

func main4() {

	tempFile, err := os.CreateTemp("./Files", "logs.text")
	if err != nil {
		log.Fatal(err)
	}

	defer func(){
		fmt.Println("Closing the temp files", tempFile.Name())
		tempFile.Close()
		os.Remove(tempFile.Name())
	}()

	_, err = tempFile.Write([]byte("Hello World\n"))
	if err != nil {
		log.Fatal(err)
		tempFile.Close()
	}
	

	//dir
	tempDir, err := os.MkdirTemp("./Files", "my_app_logs")
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		fmt.Println("Removing Temp Dir")
		os.Remove(tempDir)
	}()
	

}