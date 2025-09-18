package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Pokedex struct {
	Pokemon []Pokemon `json:"pokemon"`
}

type Pokemon struct {
	Number            string               `json:"num"`
	Name              string               `json:"name"`
	Image             string               `json:"img"`
	Height            string               `json:"height"`
	Weight            string               `json:"weight"`
	Type              []string             `json:"type"`
	Weaknesses        []string             `json:"weaknesses"`
	PreviousEvolution []Previous_evolution `json:"prev_evolution"`
	NextEvolution     []Next_evolution     `json:"next_evolution"`
}

type Next_evolution struct {
	Number string `json:"num"`
	Name   string `json:"name"`
}

type Previous_evolution struct {
	Number string `json:"num"`
	Name   string `json:"name"`
}

func main() {
	//Open json file
	data, err := os.ReadFile("pokedex.json")
	if err != nil {
		log.Fatal(err)
	}

	//Parse json data
	var pokedex Pokedex
	err = json.Unmarshal(data, &pokedex)
	if err != nil {
		panic(err)
	}

	//Display 10 first pokemon infos
	for i := range 10 {
		fmt.Println("Number :", pokedex.Pokemon[i].Number)
		fmt.Println("Name :", pokedex.Pokemon[i].Name)
		fmt.Println("Types :", pokedex.Pokemon[i].Type)
		fmt.Println("Height :", pokedex.Pokemon[i].Height)
		fmt.Println("Weight :", pokedex.Pokemon[i].Weight)
		fmt.Println("Weaknesses :", pokedex.Pokemon[i].Weaknesses)
		fmt.Println("Previous evolution :", pokedex.Pokemon[i].PreviousEvolution)
		fmt.Println("Next evolution :", pokedex.Pokemon[i].NextEvolution)
	}
}
