package main

import "fmt"

type Address struct {
	City string
	Zip  string
}

type Person struct {
	Name    string
	Age     int
	Address *Address // Con trỏ đến struct Address
}

func main() {
	addr := &Address{
		City: "HCM",
		Zip:  "700000",
	}

	p := Person{
		Name:    "Tú",
		Age:     20,
		Address: addr,
	}

	fmt.Println(p.Address.City) // HCM
}
