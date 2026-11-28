package main

import (
	"fmt"
	"os"
	"regexp"
)

func main3() {
	text1 := " Hello World! Welcome to GO"

	regGo, err := regexp.Compile(`GO`)
	if(err != nil){
		fmt.Println(err);
		os.Exit(1)
	}

	fmt.Printf("Text '%s', matches 'GO': %t\n",
	 text1, regGo.MatchString(text1))

	text2 := "Product codes: P123, X342, P34582"
	rProductP := regexp.MustCompile(`[a-zA-Z]\d+`)
	firstProduct := rProductP.FindString(text2)
	fmt.Println(firstProduct)
	allProducts := rProductP.FindAllString(text2, -1)
	fmt.Println(allProducts)

}