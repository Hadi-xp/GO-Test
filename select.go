// package main

// import (
// 	"fmt"
// 	"time"
// )

// func server1(ch chan string) {
// 	time.Sleep(6 * time.Second)
// 	ch <- "server1"
// }
// func server2(ch chan string) {
// 	time.Sleep(3 * time.Second)
// 	ch <- "server2"
// }
// func main() {
// 	outPut1 := make(chan string)
// 	outPut2 := make(chan string)
// 	go server1(outPut1)
// 	go server2(outPut2)

// 	select{
// 	case s1 := <- outPut1:
// 		fmt.Println(s1)
// 	case s2 := <- outPut2:
// 		fmt.Println(s2)
// 	}
// }