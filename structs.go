// package main

// import "fmt"

// type User struct {
// 	firstName string
// 	lastName  string
// 	age       int
// 	address Address
// }
// type Address struct{
// 	city string
// 	post int
// }
// func main() {
// 	newUser := User{
// 		firstName: "hadi",
// 		lastName:  "jon",
// 		age:       24,
// 		address: Address{
// 			city: "NYC",
// 			post: 23456,
// 		},
// 	}
// 	fmt.Println(newUser)
// 	fmt.Println(newUser.address.city)
// 	// anonymous struct
// 	newUser2 := struct{
// 		name string
// 		age int
// 	}{
// 		name: "hadi",
// 		age: 24,
// 	}
// 	fmt.Println(newUser2)
// }