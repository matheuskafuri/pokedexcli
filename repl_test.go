package main

import (
	"testing"
	"time"

	"github.com/matheuskafuri/pokedexcli/internal/pokecache"
)

func TestCleanUpInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "HELLO",
			expected: []string{"hello"},
		},
		{
			input:    "  Pikachu  CHARMANDER  Bulbasaur  ",
			expected: []string{"pikachu", "charmander", "bulbasaur"},
		},
		{
			input:    "single",
			expected: []string{"single"},
		},
		{
			input:    "\ttabbed\tinput\t",
			expected: []string{"tabbed", "input"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q): expected length %d, got %d", c.input, len(c.expected), len(actual))
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("cleanInput(%q)[%d]: expected %q, got %q", c.input, i, c.expected[i], actual[i])
			}
		}
	}
}

func TestGetCommands(t *testing.T) {
	commands := getCommands()

	expectedCmds := []string{"exit", "help", "map", "mapb", "explore", "catch", "inspect", "pokedex"}
	for _, name := range expectedCmds {
		cmd, ok := commands[name]
		if !ok {
			t.Errorf("expected command %q to be registered", name)
			continue
		}
		if cmd.name != name {
			t.Errorf("command %q has name %q", name, cmd.name)
		}
		if cmd.callback == nil {
			t.Errorf("command %q has nil callback", name)
		}
		if cmd.description == "" {
			t.Errorf("command %q has empty description", name)
		}
	}
}

func newTestConfig() *config {
	return &config{
		cache:   pokecache.NewCache(5 * time.Minute),
		pokedex: make(map[string]Pokemon),
	}
}

func TestCommandMapbFirstPage(t *testing.T) {
	cfg := newTestConfig()
	err := commandMapb(cfg, nil)
	if err != nil {
		t.Errorf("expected no error on first page, got %v", err)
	}
}

func TestCommandExploreNoArgs(t *testing.T) {
	cfg := newTestConfig()
	err := commandExplore(cfg, []string{})
	if err == nil {
		t.Error("expected error when no args provided")
	}
}

func TestCommandCatchNoArgs(t *testing.T) {
	cfg := newTestConfig()
	err := commandCatch(cfg, []string{})
	if err == nil {
		t.Error("expected error when no args provided")
	}
}

func TestCommandInspectNoArgs(t *testing.T) {
	cfg := newTestConfig()
	err := commandInspect(cfg, []string{})
	if err == nil {
		t.Error("expected error when no args provided")
	}
}

func TestCommandInspectNotCaught(t *testing.T) {
	cfg := newTestConfig()
	err := commandInspect(cfg, []string{"pikachu"})
	if err != nil {
		t.Errorf("expected no error for uncaught pokemon, got %v", err)
	}
}

func TestCommandInspectCaughtPokemon(t *testing.T) {
	cfg := newTestConfig()
	cfg.pokedex["pikachu"] = Pokemon{
		Name:   "pikachu",
		Height: 4,
		Weight: 60,
		Stats: []Stat{
			{BaseStat: 35, Stat: struct {
				Name string `json:"name"`
			}{Name: "hp"}},
		},
		Types: []Type{
			{Type: struct {
				Name string `json:"name"`
			}{Name: "electric"}},
		},
	}
	err := commandInspect(cfg, []string{"pikachu"})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestCommandPokedexEmpty(t *testing.T) {
	cfg := newTestConfig()
	err := commandPokedex(cfg, nil)
	if err != nil {
		t.Errorf("expected no error for empty pokedex, got %v", err)
	}
}

func TestCommandPokedexWithPokemon(t *testing.T) {
	cfg := newTestConfig()
	cfg.pokedex["pikachu"] = Pokemon{Name: "pikachu"}
	cfg.pokedex["charmander"] = Pokemon{Name: "charmander"}
	err := commandPokedex(cfg, nil)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
