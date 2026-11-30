package main

import "fmt"

func main() {
	// age := 19

	// if age >= 18 {
	// 	fmt.Println("Adult")
	// } else {
	// 	fmt.Println("Not Adult")
	// }

	// age := 11
	//
	//	if age >= 18 {
	//		fmt.Println("Adult")
	//	} else if age >= 12 {
	//
	//		fmt.Println("Teenager")
	//	} else {
	//
	//		fmt.Println("Kid")
	//	}

	// 	var role = "admin"
	// 	var hasPermissions = true
	//
	// 	if role == "admin" && hasPermissions {
	// 		fmt.Println("Allowed")
	// 	}

	// we can declare a variable inside constructor
	if age := 15; age >= 18 {
		fmt.Println("Adult", age)
	} else if age >= 12 {
		fmt.Println("Teen", age)
	}

	// go does not have ternary operator
}
