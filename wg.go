// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func worker1(wg *sync.WaitGroup) {
// 	 defer wg.Done()
// 	fmt.Println("downloading")
// }
// func worker2(wg *sync.WaitGroup) {
// 	 defer wg.Done()
// 	fmt.Println("creating")
// }
// func worker3(wg *sync.WaitGroup) {
// 	 defer wg.Done()
// 	fmt.Println("saving")
// }

// func main() {

// 	var wg sync.WaitGroup
// 	wg.Add(3)

// 	go worker1(&wg)
// 	go worker2(&wg)
// 	go worker3(&wg)
// 	wg.Wait()

// 	fmt.Println("end")


// }