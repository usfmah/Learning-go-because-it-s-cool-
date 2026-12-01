package main 

import "fmt"

func main() {
	const pi = 3.141; 

	area := pi * 5 * 5; 

	fmt.Println(area)
	
	const firstName = "Yousuf"
	const seconedName = "Mahmoud"
	const fullName = firstName + " " + seconedName
	
	fmt.Println(fullName)
	// Consts in go must be computed in the compile time, while in something like TS it's computed at the runtime.
	// Both means that the variable cannot be reassigned. 
}

