package main

import (
	"fmt"
	"sync"
	"time"
)

func stayHumbel(message string, duration time.Duration, wg* sync.WaitGroup){
	time.Sleep(duration)
	fmt.Println("Stay Humble: ",message, time.Now().Second())
	defer wg.Done()
}


func sayHi(message string, duration time.Duration, wg* sync.WaitGroup){
	waitGroup := sync.WaitGroup{}
	waitGroup.Add(1)
	go stayHumbel(message, time.Duration(2) * duration, &waitGroup)
	
	time.Sleep(duration)
	fmt.Println("Hi Functions: ",message, time.Now().Second())
	defer wg.Done()
	waitGroup.Wait()
}

/*
		Rules for wait group
	1. Add outside of the goroutine
	2. You must decrease the counter by Calling wg.Done inside the goroutine
	3. Do not forget to call wg.Wait()
	4. Always pass a reference/pointer of the wait group variable instead of a copy
*/

func main2() {
	var wg sync.WaitGroup
	fmt.Println("Starting Time: ", time.Now().Second())
	totalJobs := 5
	for i := 1; i<=totalJobs;i++{
		wg.Add(1)
		go sayHi(fmt.Sprintf("JOB %d", i),
		 time.Duration(i) * time.Second, &wg)
	}
	wg.Wait()
}