// JSON tags: control the key names when a struct becomes JSON.
//
// Problem: without tags, encoding/json uses the Go field names as keys,
// like "Name". Most APIs expect keys like "name".
//
// Fix: json:"name" turns the Name field into a "name" key. main runs both,
// so you can compare.
//
// Note: Address is embedded, so its fields appear at the top level of the
// JSON, not nested under "Address".
//
// Real use:
//   - API request and response bodies, where the JSON uses lowercase or
//     snake_case keys.
//   - config files, and messages sent through queues like Kafka.
//   - json:"-" to hide a field like a password, and json:",omitempty" to
//     skip empty values.
//
// Run: go run ./01-fundamentals/07-structs/03-json-tags
package main

import (
	"encoding/json"
	"fmt"
)

// plainUser has no tags, so its JSON keys are the Go field names.
type plainUser struct {
	Name  string
	Email string
}

// Address is where a user lives. The tags set the JSON key names.
type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
}

// User has its own fields, plus Address embedded. Embedded fields show
// up at the top level of the JSON, not under an "Address" key.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Address
}

func main() {
	plain, err := json.Marshal(plainUser{"Asif", "asif@example.com"})
	if err != nil {
		panic(err)
	}
	fmt.Println("problem, no tags:", string(plain))

	address := Address{
		"House 1, Road 2, Example Area",
		"Dhaka",
	}

	user := User{
		"Asif",
		"asif@example.com",
		"+880 1700-000000",
		address,
	}

	serialized, err := json.Marshal(user)
	if err != nil {
		panic(err)
	}

	fmt.Println("fix, with tags:  ", string(serialized))
}
