package main

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	Street  string `json: "street"`
	City    string `json: "city"`
	Zipcode string `json: "zipcode"`
}

type ContactInfo struct {
	Email string `json: "email"`
	Phone string `json: "phone"`
}

type Customer struct {
	ID       int         `json: "id"`
	Name     string      `json: "name"`
	Shipping Address     `json: "shipping"`
	Billing  Address     `json: "billing"`
	Contact  ContactInfo `json: "contact"`
}

func main() {
	customer := Customer{
		ID:   001,
		Name: "Ositadinma Divine Akachukwu",
		Shipping: Address{
			Street:  "Ebereke Street",
			City:    "Port Harcourt",
			Zipcode: "10100",
		},
		Billing: Address{
			Street:  "Adekunle Street",
			City:    "Ebutte Meta",
			Zipcode: "10300",
		},
		Contact: ContactInfo{
			Email: "akindivine587@gmail.com",
			Phone: "09133905589",
		},
	}

	fmt.Println("Customer: ", customer)

	jsonData, err := json.MarshalIndent(customer, "", " ")
	if err != nil {
		fmt.Println("Error occurred: ", err)
		return
	}
	fmt.Println(string(jsonData))
}
