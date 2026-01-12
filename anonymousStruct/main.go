package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	config := struct {
		Host  string `json: "host"`
		Port  int    `json: "port"`
		Debug bool   `json: "debug"`
	}{
		Host:  "localhost",
		Port:  8080,
		Debug: true,
	}

	fmt.Println("Sever Config: ", config)

	jsonData, err := json.MarshalIndent(config, "", " ")
	if err != nil {
		fmt.Println("Error occurred: ", err)
		return
	}
	fmt.Println(string(jsonData))

	responsePayload := struct {
		Status  string
		Code    int
		Message string
	}{
		Status:  "success",
		Code:    200,
		Message: "Operation completed",
	}
	fmt.Println("Response Payload: ", responsePayload)

	jsonData2, err := json.MarshalIndent(responsePayload, "", " ")
	if err != nil {
		fmt.Println("Error occurred: ", err)
		return
	}
	fmt.Println(string(jsonData2))
}
