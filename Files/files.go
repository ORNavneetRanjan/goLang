package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main1() {

	data := "Welcome to the Go Programming language!"
	filepath := "./Files/text.txt"
	err := os.WriteFile(filepath, []byte(data), 0644)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Done Writing")

	content, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(content))

	file2, err := os.Create(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer file2.Close()

	_, err = file2.WriteString("Welcome to this world")
	if err != nil {
		log.Fatal(err)
	}
	filepath = "./Files/sample.txt"
	printContent(filepath)
	newFile, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer newFile.Close()

	_, _ = newFile.WriteString("\n-C\n")
	_, _ = newFile.WriteString("-Ruby\n")
	_, _ = newFile.WriteString("-Fortan\n")
	_, _ = newFile.WriteString("-MIPS\n")
	_, _ = newFile.WriteString("-Rust\n")
	printContent(filepath)
}

func printContent(filepath string) {
	newFile, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer newFile.Close()

	scanner := bufio.NewScanner(newFile)
	lineNum := 1
	fmt.Println("-----------File Content----------")
	for scanner.Scan() {
		fmt.Println(lineNum, scanner.Text())
		lineNum++
	}
	if err := scanner.Err(); err != nil {
		if err != io.EOF{
			log.Fatal(err)
		}
	}
}