package main

import (
	"fmt"
	"sync"
)

func main6() {

	jobs := make(chan int, 5)
	done :=	sync.WaitGroup{}
	done.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		for {
			r, ok := <-jobs
			if !ok {
				fmt.Println("Channel Closed")
				
				return
			}
			fmt.Println("Got this message", r)
		}
	}(&done)
	
	for i:= 1; i<= 3;i++ {
		jobs <- i
		fmt.Println("Sending: ", i)
	}
	close(jobs)
	done.Wait()
}

func closeUsingTwo(){
	jobs := make(chan int, 5)
	done := make(chan bool)
	go func() {
		for {
			r, ok := <-jobs
			if !ok {
				fmt.Println("Channel Closed")
				done <- true
				return
			}
			fmt.Println("Got this message", r)
		}
	}()
	
	for i:= 1; i<= 3;i++ {
		jobs <- i
		fmt.Println("Sending: ", i)
	}
	close(jobs)
	<-done
}

