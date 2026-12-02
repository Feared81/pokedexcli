package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Println("\nWelcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmt := range cfg.commands {
		fmt.Printf("%s: %s\n", cmt.name, cmt.description)
	}
	fmt.Println()
	return nil
}
