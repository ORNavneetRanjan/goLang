package main

import (
	"fmt"
	"time"
)

func main3() {
	messages := make(chan string) //unbuffered Channel

	go func() {
		fmt.Println("Sending a message to messages channel")
		messages <- "Hello From Messagee Channel"
	}()

	go func() {
		fmt.Println("Sending a message to messages channel")
		messages <- "Hello From Messagee Channel"
	}()

	go func() {
		fmt.Println("Sending a message to messages channel")
		messages <- "Hello From Messagee Channel"
	}()

	time.Sleep(1 * time.Second)

	fmt.Println("About to get message from channel")
	msg := <- messages
	fmt.Println(msg)
	for i  := 0; i <2;i++ {
		fmt.Println(<- messages)
	}
	

}