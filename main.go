package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Pokemon struct {
	Number string `json:"num"`
	Name   string `json:"name"`
	Image  string `json:"img"`
	Height string `json:"height"`
	Weight string `json:"weight"`
	// Type               string  `json:"type"`
	// Weakness           string  `json:"weaknesses"`
	// Previous_evolution string  `json:"prev_evolution"`
	// Next_evolution     string  `json:"next_evolution"`
}

func main() {
	//Open json file
	jsonFile, err := os.Open("pokedex.json")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Successfully open pokedex.json")
	defer jsonFile.Close()

	byteValue, _ := io.ReadAll(jsonFile)
	var pokemons Pokemon
	err = json.Unmarshal(byteValue, &pokemons)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", pokemons)
}
