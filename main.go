package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/matheuskafuri/pokedexcli/internal/pokecache"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	cfg := &config{
		cache:   pokecache.NewCache(5 * time.Minute),
		pokedex: make(map[string]Pokemon),
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()
		cleaned := cleanInput(userInput)
		if len(cleaned) == 0 {
			continue
		}
		commandName := cleaned[0]
		cmd, ok := commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		args := cleaned[1:]
		err := cmd.callback(cfg, args)
		if err != nil {
			fmt.Println(err)
		}
	}
}
