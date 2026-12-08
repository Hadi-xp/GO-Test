// package main

// import "fmt"

// type User struct {
// 	firstName string
// 	lastName  string
// 	age       int
// }

// func (user User) print() {
// 	fmt.Println(user.firstName)
// }
// func (user *User) changeName(newName string){
// 	user.firstName = newName
// }
// func (user *User) changeAge(newAge int){
// 	user.age = newAge
// }
// func main() {
// 	newUser := User{
// 		firstName: "hadi",
// 		lastName: "jon",
// 		age: 24,
// 	}
// 	fmt.Println(newUser)
// 	newUser.changeName("newHadi")
// 	newUser.changeAge(34)
// 	fmt.Println(newUser)
// }