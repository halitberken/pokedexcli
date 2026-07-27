# pokedexcli

A command-line Pokedex written in Go. Explore the Pokemon world map, catch Pokemon, inspect the ones you've caught, and build your own Pokedex — all powered by the [PokeAPI](https://pokeapi.co/).

## Features

- **Interactive REPL** — a `Pokedex >` prompt that reads commands until you exit
- **Map exploration** — page forward and backward through PokeAPI location areas
- **Location exploring** — list the Pokemon found in a given location area
- **Catching mechanic** — throw a Pokeball with catch odds based on a Pokemon's base experience
- **Personal Pokedex** — inspect and list every Pokemon you've caught
- **Response caching** — API responses are cached in memory to reduce redundant network calls

## Requirements

- [Go](https://go.dev/) 1.26 or later

## Installation

Clone the repository and build the binary:

```bash
git clone https://github.com/halitberken/pokedexcli.git
cd pokedexcli
go build -o pokedexcli
```

Or run it directly without building:

```bash
go run .
```

## Usage

Start the REPL:

```bash
./pokedexcli
```

You'll be greeted with a prompt:

```
Pokedex >
```

### Commands

| Command | Description |
| --- | --- |
| `help` | Displays a help message |
| `map` | Get the next page of location areas |
| `mapb` | Get the previous page of location areas |
| `explore <location_name>` | List the Pokemon found in a location area |
| `catch <pokemon_name>` | Attempt to catch a Pokemon and add it to your Pokedex |
| `inspect <pokemon_name>` | View details of a Pokemon you've caught |
| `pokedex` | List all Pokemon currently in your Pokedex |
| `exit` | Exit the Pokedex |

### Example session

```
Pokedex > map
canalave-city-area
eterna-city-area
pastoria-city-area
...

Pokedex > explore pastoria-city-area
Exploring pastoria-city-area...
Found Pokemon:
 - tentacool
 - magikarp
 - gyarados

Pokedex > catch magikarp
Throwing a Pokeball at magikarp...
magikarp was caught!
You may now inspect it with the inspect command.

Pokedex > inspect magikarp
Name: magikarp
Height: 9
Weight: 100
Stats:
  -hp: 20
  -attack: 10
  -defense: 55
  ...
Types:
  - water

Pokedex > pokedex
Your Pokedex:
 - magikarp

Pokedex > exit
Closing the Pokedex... Goodbye!
```

## How catching works

Catch odds scale with a Pokemon's base experience: a random number is rolled against its base experience stat, so Pokemon with lower base experience are easier to catch, while stronger, higher base-experience Pokemon are more likely to escape.

## Project structure

```
.
├── main.go              # Entry point, wires up the PokeAPI client and config
├── repl.go               # REPL loop and command registry
├── command_help.go       # `help` command
├── command_map.go        # `map` / `mapb` commands
├── command_explore.go    # `explore` command
├── command_catch.go       # `catch` command
├── command_inspect.go    # `inspect` command
├── command_pokedex.go     # `pokedex` command
├── command_exit.go        # `exit` command
├── internal/pokeapi/     # PokeAPI client and response caching
└── repl_test.go           # Tests for input parsing
```

## Testing

Run the test suite with:

```bash
go test ./...
```

## Acknowledgements

- [PokeAPI](https://pokeapi.co/) for the Pokemon data
- Built as part of a Go learning project on building CLI tools

## License

No license has been specified for this project yet.
