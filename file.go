package main

import (
	"fmt"
	"os"
)

func main() {
	// content, err := os.ReadFile("test.txt")
	// if err != nil {
	// 	fmt.Println("file reading error",err)
	// 	return
	// }
	// fmt.Println(string(content))
	f,err := os.Create("test2.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	cont,err := f.WriteString("hadi")
	if err != nil {
		fmt.Println(err)
		f.Close()
		return
	}
	fmt.Println(cont)
	f.Close()

}