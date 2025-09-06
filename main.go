package main

import (
	"fmt" // printing word
	"log"
	"os"
	"strconv"
)

func main() {
	fmt.Println("Welcome to cli calculator")

	x , err := strconv.Atoi(os.Args[2]) 
		if err != nil {log.Fatal(err)}
	y , err := strconv.Atoi(os.Args[3])
		if err != nil {log.Fatal(err)}

switch os.Args[1] {
	case "add":
		fmt.Println("result:", x+y)
	case "sub":
		fmt.Println("result:", x-y)
	case "multi":
		fmt.Println("result:", x*y)
	case "div":
		fmt.Println("result:", x/y)
	
	default:
		fmt.Println("Unknown operation", os.Args[1])

	}

// Option 2 :

	// if (os.Args[1]) == "add" {
	// 	result := x + y
	// 	fmt.Println("result:",result)
	// } 
	// if (os.Args[1]) == "sub" {
	// 	result := x - y
	// 	fmt.Println("result:",result)
	// } 
	// if (os.Args[1]) == "mul" {
	// 	result := x * y
	// 	fmt.Println("result:",result)
	// } 
	// if (os.Args[1]) == "div" {
	// 	result := x / y
	// 	fmt.Println("result:",result)
	// } 

	
}


