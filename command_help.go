package main

import "fmt"

func commandHelp() error {
	fmt.Println("\nWelcome to the Pokedex!")
	fmt.Println("Usage:\n")
	for _, cmt := range getCommands() {
		fmt.Printf("%s: %s\n", cmt.name, cmt.description)
	}
	fmt.Println()
	return nil
}
