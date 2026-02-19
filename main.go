package main

import (
	"encoding/json"
	"fmt"
)

type Result struct {
	Name string `json:"name"`
	Status string `json:"status"`
}

func main() {
	people := []Result {
		{
			Name: "Alice",
		},
		{
			Name: "Bob",
		},
		{
			Name: "Charlie",
		},
	}

	for i := range people {
		if people[i].Name == "Charlie" {
			people[i].Status = "Rejected"
		} else {
			people[i].Status = "Accepted"
		}
	}

	output, err := json.MarshalIndent(people, "", "  ")
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(string(output))
}