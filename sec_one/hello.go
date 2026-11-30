package main 

import "fmt" 

func main() {
	fmt.Println("Not hello World")

	var username string
	username = "usfmah"

	var isAdmin bool 
	isAdmin = true 

	var permissions int 
	permissions = 0x1F

	var costPerSMS float64
	costPerSMS = 22.4
	

	fmt.Println("username:", username)
	fmt.Println("isAdmin:", isAdmin)
	fmt.Println("permissions:", permissions)
	fmt.Println("costPerSMS:", costPerSMS)
	
}
