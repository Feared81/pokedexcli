# Pokedex CLI

A command-line Pokédex written in Go. Explore the Pokémon world through the [PokéAPI](https://pokeapi.co/), find out which Pokémon live in each area, try to catch them, and inspect the ones you've caught, all from an interactive prompt.

## Motivation

I built this as part of Boot.dev's *Build a Pokedex* guided project. The goal was hands-on practice with:

- Building a REPL (read-eval-print loop) that reads commands and dispatches them through a command registry
- Calling a real REST API and decoding its JSON responses into Go structs
- Following paginated API results forward and backward
- Writing a thread-safe in-memory cache with automatic expiry, using a mutex and a background goroutine
- Organizing a Go module into internal packages and testing it with Go's `testing` package

## Quick Start

**Requirements:** Go 1.27 or newer and an internet connection (the data comes from PokéAPI).

```bash
git clone https://github.com/Feared81/pokedexcli.git
cd pokedexcli
go build
./pokedexcli
```

`go build` compiles the program into a `pokedexcli` executable, and `./pokedexcli` starts the prompt. You can also skip the build step and run `go run .`.

## Usage

Type a command at the `Pokedex >` prompt. Input isn't case-sensitive.

| Command | What it does |
|---|---|
| `help` | List the available commands |
| `map` | Show the next 20 location areas |
| `mapb` | Show the previous 20 location areas |
| `explore <area>` | List the Pokémon that can be found in an area |
| `catch <pokemon>` | Throw a Poké Ball and try to catch a Pokémon |
| `inspect <pokemon>` | Show the height, weight, stats and types of a Pokémon you've caught |
| `pokedex` | List every Pokémon you've caught |
| `exit` | Quit the program |

An example session:

```text
Pokedex > map
canalave-city-area
eterna-city-area
...
Pokedex > explore canalave-city-area
Exploring canalave-city-area...
Found Pokemon:
 - tentacool
 - tentacruel
 ...
Pokedex > catch tentacool
Throwing a Pokeball at tentacool...
tentacool was caught!
You may now inspect it with the inspect command.
Pokedex > inspect tentacool
Name: tentacool
Height: 9
Weight: 455
...
```

Catching is random, and stronger Pokémon are harder to catch. The chance of success is `100 / (100 + base experience)`, so a Pokémon with 50 base experience is caught about two times in three. Caught Pokémon are kept for the current session only; they're gone when you exit.

## How it works

```text
main.go                       creates the API client and starts the REPL
repl.go                       the prompt loop, input cleaning, and the command registry
command_*.go                  one file per command
internal/pokeapi/             the PokéAPI client: requests and the structs responses decode into
internal/pokecache/           the in-memory response cache
```

Every API response is cached in memory, keyed by its URL, so going back over pages or areas you've already seen is instant and doesn't call the API again. Cache entries expire after 5 minutes: a background goroutine checks on a timer and removes old entries, and a mutex keeps the cache safe while the REPL and that goroutine both use it. Requests time out after 5 seconds.

## Tests

```bash
go test ./...
```

The tests cover input cleaning (extra spaces, empty input, mixed case) and the cache (adding and reading entries, and removing them once they expire).

## Contributing

Suggestions and improvements are welcome, though this is a small learning project.

1. Fork the repository.
2. Create a branch for your change: `git checkout -b my-feature`
3. Make your changes and run `go test ./...`.
4. Commit with a clear message and push the branch to your fork.
5. Open a pull request describing what you changed and why.

If you find a bug, please open an issue that describes what happened and how to reproduce it.
