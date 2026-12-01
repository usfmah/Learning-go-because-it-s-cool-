package main 

import "fmt"

func main() {
	const name = "Yousuf"
	const age = 20

	s := fmt.Sprintf("I am %v years old", age)
	
	fmt.Println(s)

	m:= fmt.Sprintf("I am %v years old", "some number")
	
	fmt.Println(m)

	// %v = var, %s = string, %d = int, %f = float => %.2f => w decimal places 


}
