// package main

// import "fmt"

// type Get interface {
// 	getName() string
// 	getAge() int
// }
// type User struct {
// 	name string
// 	age  int
// }

// func (user User) getName() string {
// 	return user.name
// }
// func (user User) getAge() int {
// 	return user.age
// }
// func GetName(g Get) {
// 	fmt.Println(g.getName())
// }
// func getAge(g Get) {
// 	fmt.Println(g.getAge())
// }

// func main() {
// 	newUser := User{
// 		name: "hadi",
// 		age: 24,
// 	}
// 	GetName(newUser)
// 	getAge(newUser)
// }