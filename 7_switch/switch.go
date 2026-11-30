package main

import "fmt"

func main() {
	// simple switch
	// 	i := 5
	//
	// 	switch i {
	// 	case 1:
	// 		fmt.Println("one")
	// 	case 2:
	// 		fmt.Println("two")
	// 	case 3:
	// 		fmt.Println("three")
	// 	default:
	// 		fmt.Println("Other")
	// 	}

	// multiple condition switch
	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("It's Weekend")
	// default:
	// 	fmt.Println("Workday :(")
	// }

	// type switch
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("Integer")
		case string:
			fmt.Println("String")
		case bool:
			fmt.Println("Boolean")
		default:
			fmt.Println("Other Type", t)
		}
	}

	whoAmI(55)
}
