// package main

// import "fmt"

// func calculate(ch chan int) {
//     result := 100
//     ch <- result
// }

// func main() {
//     ch := make(chan int)

//     go calculate(ch)

//     result := <-ch

//     fmt.Println(result)
// }