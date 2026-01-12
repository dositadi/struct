package main

import "fmt"

type Product struct {
	ProductID   string
	Name        string
	Description string
	Price       string
	Quantity    string
}

type User struct {
	ID       int
	Name     string
	Email    string
	IsActive bool
}

func main() {
	var user1 User
	fmt.Println("User1: ", user1)

	user2 := User{ID: 1, Name: "Divine", Email: "akindivine587@gmail.com", IsActive: true}
	fmt.Println("User2: ", user2)

	product1 := Product{ProductID: "301zwd", Name: "Yoghurt", Description: "Hollandia all milk", Price: "1200", Quantity: "5"}
	fmt.Println("Product: ", product1)
}
