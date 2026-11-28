package main

import "fmt"

type ConfigItem struct {
	Key   string
	Value interface{}
	IsSet bool
}

/*
	%v : defaulte fromating
	%+v : Objects 
	%%	: Bypass percent
	%#v :
	%T	: Type of
	%s	:	string
	%d	:	Integer
	%f	: Float (with precison %.xf)
	%t	: boolean
	%q	: 
	%w	: wrapping
*/
func (c ConfigItem) String() string {
	return fmt.Sprintf("Key: %s, Value: %v, IsSet: %t\n",
	 c.Key, c.Value, c.IsSet)
}


func main1() {
	appName := "EnvParser"
	version := 1.2
	port := 8000
	isRunning := true;

	item1 := ConfigItem {Key: appName, Value: version, IsSet: isRunning,}

	status := fmt.Sprintf("Application: %s (Version: %.1f) running on Port %d. Enabled: %t",
		appName, version, port, isRunning)
	
	fmt.Print(item1)
	fmt.Println(status)

	item2 := ConfigItem {
		Key: appName, 
		Value: map[string]string{"Key" : "Value",},
		IsSet: isRunning,
	}

	item3 := ConfigItem {
		Key: appName, 
		Value: 1000,
		IsSet: isRunning,
	}

	item4 := ConfigItem {
		Key: appName, 
		Value: false,
		IsSet: isRunning,
	}

	fmt.Printf("Item2 (%%v) : %v\n", item2)
	fmt.Printf("Item3 (%%+v): %+v\n", item3)
	fmt.Printf("Item 4 (%%#v): %#v\n", item4)

}
