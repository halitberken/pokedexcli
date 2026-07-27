package main

import (
	"time"

	"github.com/halitberken/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Minute, 5*time.Second)

	cfg := &config{
		pokeapiClient: pokeClient,
		Pokedex:       make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
