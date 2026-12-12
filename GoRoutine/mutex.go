package main

import (
	"fmt"
	"sync"
	"time"
)

type BankAccount struct {
	balance int
	mutex 	sync.Mutex
}

func (b *BankAccount) Deposite(amount int) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.balance += amount
	fmt.Println("Deposited: ", amount)
}

func (b *BankAccount) Withdraw(amount int){
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if(b.balance < amount) {
		fmt.Println("Invalid Transaction")
		return
	}
	b.balance -= amount
	fmt.Println("Withdrawn: ", amount)
}

func (b *BankAccount) GetBalance() int{
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.balance
}

func main() {

	var WaitGroup sync.WaitGroup
	var acc1 = &BankAccount{
		balance: 100,
	}

	for i:=range 10 {
		WaitGroup.Add(1)
		go func(amount int) {
			defer WaitGroup.Done()
			time.Sleep(time.Duration(amount) * time.Microsecond)
			acc1.Deposite(amount)
		}(i+1)
	}


	for i:= range 5 {
		WaitGroup.Add(1)
		go func(amount int) {
			defer WaitGroup.Done()
			time.Sleep(time.Duration(amount) * time.Microsecond)
			acc1.Withdraw(amount * 10)
		}(i+1)
	}
	
	WaitGroup.Wait()
	fmt.Println(acc1.GetBalance())

	counter := 0 //critical section
	var wg sync.WaitGroup
	var mutex sync.Mutex

	for range 10 {
		wg.Add(1)
		go func(){
			defer wg.Done()
			mutex.Lock()
			counter++
			mutex.Unlock()
		}()
	}


	wg.Wait()
	fmt.Println(counter)

}