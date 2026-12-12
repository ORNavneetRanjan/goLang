package main

import "fmt"

func main5() {
	channel := make(chan string, 3)
	fmt.Println("Sending message to buffered channel")
	channel <- "first message"
	channel <- "Second message"
	channel <- "Third message"
 
	fmt.Println(<-channel)
	channel <- "Fourth message"
	for i := 0;i<3;i++{
		fmt.Println(<-channel)
	}
}