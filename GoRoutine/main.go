package main

import (
	"fmt"
	"time"
)

func sayHello(message string, delay time.Duration){
	time.Sleep(delay)
	fmt.Println("SayHello", message)
}

func main1() {
	fmt.Println("Hello from Main() GoRoutine")

	sayHello("Hello World", time.Second)

	fmt.Println("Last Message from Main() GoRoutine")
	time.Sleep(2*time.Second)
}