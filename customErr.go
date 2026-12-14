// package main

// import (
// 	"errors"
// 	"fmt"
// )

// func calculate(number int) (int, error) {
// 	if number < 0 {
// 		return number, errors.New("the number cant be under 0")
// 	}
// 	return number,nil
// }
// func main() {
// 	number := -1
// 	num,err := calculate(number)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	fmt.Println(num)
	
// }