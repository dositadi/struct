package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type APIUser struct {
	ID        int    `json: "id"`
	UserName  string `json: "username"`
	Email     string `json: "email, omitempty"`
	IsAdmin   bool   `json: "isadmin"`
	CreatedAt string `json: "createdat"`
}

func main() {
	user := APIUser{ID: 01, UserName: "dositadi", Email: "akindivine587@gmail.com", IsAdmin: true, CreatedAt: time.DateTime}
	fmt.Println("User Struct: ", user)

	// Marshalling the user
	json1, err := json.MarshalIndent(user, "", " ") // for nice printing
	if err != nil {
		fmt.Println("Error marshalling struct")
		return
	}
	fmt.Println("Struct JSON: ")
	fmt.Println(string(json1))

	user2 := APIUser{ID: 02, UserName: "dositadi", IsAdmin: true, CreatedAt: time.DateTime}
	fmt.Println("User2 Struct: ", user2)

	// Marshalling the user with omit empty
	jsonWithOmitEmpty, err2 := json.MarshalIndent(user2, "", " ") // for nice printing
	if err2 != nil {
		fmt.Println("Error marshalling struct")
		return
	}
	fmt.Println("Struct JSON: ")
	fmt.Println(string(jsonWithOmitEmpty))

	// Umarshalling a json
	jsonString := `{
		"id":    101,
		"username":  "divsmart",
		"email":      "akindivine543@gmail.com",
		"isadmin":   true,
		"createdat": "2006-01-02 15:04:00"
	}`

	var newUser APIUser
	err3 := json.Unmarshal([]byte(jsonString), &newUser)
	if err3 != nil {
		fmt.Println("Error Unmarshalling Json Data: ", err3)
		return
	}
	fmt.Println("newUser: ", newUser)
}
