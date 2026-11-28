package main

import (
	"fmt"
	"unicode"
)

func main2() {
	userName := "test"
	password := "こんにちは"
	array := []rune{'ん', '2', 'に'}
	fmt.Println(len(userName), len(password))
	for _, a := range array {
		
		fmt.Println(unicode.IsLetter(a) ,unicode.IsDigit(a))
		if(unicode.IsDigit(a)){
			fmt.Println(a)
		}else{
			fmt.Println(string(a));
		}
	}
}