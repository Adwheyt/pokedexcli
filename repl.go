package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Adwheyt/pokedexcli/internal/pokecache"
)

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	c := config{"https://pokeapi.co/api/v2/location-area/", "null", pokecache.NewCache(5 * time.Minute), make(map[string]pokeDetails)}

	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		words := cleanInput(text)

		if cmd, ok := getCommands()[words[0]]; ok {
			if len(words) == 2 {
				cmd.Callback(&c, words[1])
			} else {
				cmd.Callback(&c, "")
			}
		} else {
			fmt.Print("Unkown command\n")
		}

	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	prompt := strings.Fields(output)

	return prompt
}

func getPokedex() map[string]pokeDetails {
	dex := make(map[string]pokeDetails)

	return dex
}

// struct "describing" a command
type cliCommand struct {
	Name        string
	Description string
	Callback    func(*config, string) error
}

// URL/cache/pokedex tracking
type config struct {
	Next     string
	Previous string
	cache    pokecache.Cache
	pokedex  map[string]pokeDetails
}

// struct to store location list json
type resp struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// struct to store specific location area details
type locDetails struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

// pokemon related trash
type pokeDetails struct {
	Abilities []struct {
		Ability struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
	} `json:"abilities"`
	BaseExperience int `json:"base_experience"`
	Cries          struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	Height    int `json:"height"`
	HeldItems []struct {
		Item struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"item"`
		VersionDetails []struct {
			Rarity  int `json:"rarity"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"held_items"`
	ID                     int    `json:"id"`
	IsDefault              bool   `json:"is_default"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt  int `json:"level_learned_at"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"move_learn_method"`
			Order        any `json:"order"`
			VersionGroup struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version_group"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Name          string `json:"name"`
	Order         int    `json:"order"`
	PastAbilities []struct {
		Abilities []struct {
			Ability  any  `json:"ability"`
			IsHidden bool `json:"is_hidden"`
			Slot     int  `json:"slot"`
		} `json:"abilities"`
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
	} `json:"past_abilities"`
	PastStats []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Stats []struct {
			BaseStat int `json:"base_stat"`
			Effort   int `json:"effort"`
			Stat     struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"stat"`
		} `json:"stats"`
	} `json:"past_stats"`
	PastTypes []any `json:"past_types"`
	Species   struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
	Sprites struct {
		BackDefault      string `json:"back_default"`
		BackFemale       string `json:"back_female"`
		BackShiny        string `json:"back_shiny"`
		BackShinyFemale  string `json:"back_shiny_female"`
		FrontDefault     string `json:"front_default"`
		FrontFemale      string `json:"front_female"`
		FrontShiny       string `json:"front_shiny"`
		FrontShinyFemale string `json:"front_shiny_female"`
		Other            struct {
			DreamWorld struct {
				FrontDefault string `json:"front_default"`
				FrontFemale  any    `json:"front_female"`
			} `json:"dream_world"`
			Home struct {
				FrontDefault     string `json:"front_default"`
				FrontFemale      string `json:"front_female"`
				FrontShiny       string `json:"front_shiny"`
				FrontShinyFemale string `json:"front_shiny_female"`
			} `json:"home"`
			OfficialArtwork struct {
				FrontDefault string `json:"front_default"`
				FrontShiny   string `json:"front_shiny"`
			} `json:"official-artwork"`
			Showdown struct {
				BackDefault      string `json:"back_default"`
				BackFemale       string `json:"back_female"`
				BackShiny        string `json:"back_shiny"`
				BackShinyFemale  any    `json:"back_shiny_female"`
				FrontDefault     string `json:"front_default"`
				FrontFemale      string `json:"front_female"`
				FrontShiny       string `json:"front_shiny"`
				FrontShinyFemale string `json:"front_shiny_female"`
			} `json:"showdown"`
		} `json:"other"`
		Versions struct {
			GenerationI struct {
				RedBlue struct {
					BackDefault      string `json:"back_default"`
					BackGray         string `json:"back_gray"`
					BackTransparent  string `json:"back_transparent"`
					FrontDefault     string `json:"front_default"`
					FrontGray        string `json:"front_gray"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"red-blue"`
				Yellow struct {
					BackDefault      string `json:"back_default"`
					BackGray         string `json:"back_gray"`
					BackTransparent  string `json:"back_transparent"`
					FrontDefault     string `json:"front_default"`
					FrontGray        string `json:"front_gray"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"yellow"`
			} `json:"generation-i"`
			GenerationIi struct {
				Crystal struct {
					BackDefault           string `json:"back_default"`
					BackShiny             string `json:"back_shiny"`
					BackShinyTransparent  string `json:"back_shiny_transparent"`
					BackTransparent       string `json:"back_transparent"`
					FrontDefault          string `json:"front_default"`
					FrontShiny            string `json:"front_shiny"`
					FrontShinyTransparent string `json:"front_shiny_transparent"`
					FrontTransparent      string `json:"front_transparent"`
				} `json:"crystal"`
				Gold struct {
					BackDefault      string `json:"back_default"`
					BackShiny        string `json:"back_shiny"`
					FrontDefault     string `json:"front_default"`
					FrontShiny       string `json:"front_shiny"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"gold"`
				Silver struct {
					BackDefault      string `json:"back_default"`
					BackShiny        string `json:"back_shiny"`
					FrontDefault     string `json:"front_default"`
					FrontShiny       string `json:"front_shiny"`
					FrontTransparent string `json:"front_transparent"`
				} `json:"silver"`
			} `json:"generation-ii"`
			GenerationIii struct {
				Emerald struct {
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"emerald"`
				FireredLeafgreen struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"firered-leafgreen"`
				RubySapphire struct {
					BackDefault  string `json:"back_default"`
					BackShiny    string `json:"back_shiny"`
					FrontDefault string `json:"front_default"`
					FrontShiny   string `json:"front_shiny"`
				} `json:"ruby-sapphire"`
			} `json:"generation-iii"`
			GenerationIv struct {
				DiamondPearl struct {
					BackDefault      string `json:"back_default"`
					BackFemale       string `json:"back_female"`
					BackShiny        string `json:"back_shiny"`
					BackShinyFemale  string `json:"back_shiny_female"`
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"diamond-pearl"`
				HeartgoldSoulsilver struct {
					BackDefault      string `json:"back_default"`
					BackFemale       string `json:"back_female"`
					BackShiny        string `json:"back_shiny"`
					BackShinyFemale  string `json:"back_shiny_female"`
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"heartgold-soulsilver"`
				Platinum struct {
					BackDefault      string `json:"back_default"`
					BackFemale       string `json:"back_female"`
					BackShiny        string `json:"back_shiny"`
					BackShinyFemale  string `json:"back_shiny_female"`
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"platinum"`
			} `json:"generation-iv"`
			GenerationIx struct {
				ScarletViolet struct {
					FrontDefault string `json:"front_default"`
					FrontFemale  any    `json:"front_female"`
				} `json:"scarlet-violet"`
			} `json:"generation-ix"`
			GenerationV struct {
				BlackWhite struct {
					Animated struct {
						BackDefault      string `json:"back_default"`
						BackFemale       string `json:"back_female"`
						BackShiny        string `json:"back_shiny"`
						BackShinyFemale  string `json:"back_shiny_female"`
						FrontDefault     string `json:"front_default"`
						FrontFemale      string `json:"front_female"`
						FrontShiny       string `json:"front_shiny"`
						FrontShinyFemale string `json:"front_shiny_female"`
					} `json:"animated"`
					BackDefault      string `json:"back_default"`
					BackFemale       string `json:"back_female"`
					BackShiny        string `json:"back_shiny"`
					BackShinyFemale  string `json:"back_shiny_female"`
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"black-white"`
			} `json:"generation-v"`
			GenerationVi struct {
				OmegarubyAlphasapphire struct {
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"omegaruby-alphasapphire"`
				XY struct {
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"x-y"`
			} `json:"generation-vi"`
			GenerationVii struct {
				Icons struct {
					FrontDefault string `json:"front_default"`
					FrontFemale  any    `json:"front_female"`
				} `json:"icons"`
				UltraSunUltraMoon struct {
					FrontDefault     string `json:"front_default"`
					FrontFemale      string `json:"front_female"`
					FrontShiny       string `json:"front_shiny"`
					FrontShinyFemale string `json:"front_shiny_female"`
				} `json:"ultra-sun-ultra-moon"`
			} `json:"generation-vii"`
			GenerationViii struct {
				BrilliantDiamondShiningPearl struct {
					FrontDefault string `json:"front_default"`
					FrontFemale  any    `json:"front_female"`
				} `json:"brilliant-diamond-shining-pearl"`
				Icons struct {
					FrontDefault string `json:"front_default"`
					FrontFemale  string `json:"front_female"`
				} `json:"icons"`
			} `json:"generation-viii"`
		} `json:"versions"`
	} `json:"sprites"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	Weight int `json:"weight"`
}

// commands map
func getCommands() map[string]cliCommand {
	commands := make(map[string]cliCommand)

	commands["help"] = cliCommand{"help", "Displays a help message", commandHelp}
	commands["exit"] = cliCommand{"exit", "Exit the pokedex", commandExit}
	commands["map"] = cliCommand{"map", "Displays 20 location areas (use it again to view next 20 location areas)", commandMap}
	commands["mapb"] = cliCommand{"map", "Displays previous 20 location areas (use it again to view next 20 location areas)", commandMapb}
	commands["explore"] = cliCommand{"explore <location area name>", "Displays pokemon(s) available at the specified location area", commandExplore}
	commands["catch"] = cliCommand{"catch <pokemon name>", "(Tries to) Catch the pokemon you specified", commandCatch}
	commands["inspect"] = cliCommand{"inspect <pokemon name>", "Inspects a pokemon you caught", commandInspect}
	commands["pokedex"] = cliCommand{"pokedex", "Displays all pokemen caught by you", commandPokedex}

	return commands
}

// Supported commands by pokedexcli
func commandExit(_ *config, _ string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config, _ string) error {
	helpMsg := "Welcome to the Pokedex!\nUsage:\n\n"

	for _, val := range getCommands() {
		helpMsg += val.Name + ": " + val.Description + "\n"
	}

	fmt.Printf("%v", helpMsg)

	return nil
}

func commandMap(c *config, _ string) error {

	url := c.Next
	if url == "null" {
		fmt.Printf("You are on the last page. Use mapb navigate to previous page.\n")
		return nil
	}

	if val, ok := c.cache.Get(url); ok {

		var response resp
		if err := json.Unmarshal(val, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		for _, val := range response.Results {
			fmt.Printf("%v\n", val.Name)
		}

		c.Next = response.Next
		c.Previous = response.Previous

	} else {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("Error creating request: %w", err)
		}

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("Error sending request: %w", err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed: %v", res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("Error reading response: %w", err)
		}

		var response resp
		if err := json.Unmarshal(data, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		for _, val := range response.Results {
			fmt.Printf("%v\n", val.Name)
		}

		c.Next = response.Next
		c.Previous = response.Previous

		c.cache.Add(url, data)
	}

	return nil
}

func commandMapb(c *config, _ string) error {

	url := c.Previous
	if url == "null" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	if val, ok := c.cache.Get(url); ok {

		var response resp
		if err := json.Unmarshal(val, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		for _, val := range response.Results {
			fmt.Printf("%v\n", val.Name)
		}

		c.Next = response.Next
		c.Previous = response.Previous

	} else {

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("Error creating request: %w", err)
		}

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("Error sending request: %w", err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed: %v", res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("Error reading response: %w", err)
		}

		var response resp
		if err := json.Unmarshal(data, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		for _, val := range response.Results {
			fmt.Printf("%v\n", val.Name)
		}

		c.Next = response.Next
		c.Previous = response.Previous

		c.cache.Add(url, data)
	}

	return nil
}

func commandExplore(c *config, locName string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + locName

	if val, ok := c.cache.Get(url); ok {

		var response locDetails
		if err := json.Unmarshal(val, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		fmt.Printf("Exploring %s...\n", locName)

		for _, val := range response.PokemonEncounters {
			fmt.Printf("%v\n", val.Pokemon.Name)
		}

	} else {

		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Error getting response:%w", err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed: %v", res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("Error reading response: %w", err)
		}

		var response locDetails
		if err := json.Unmarshal(data, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		fmt.Printf("Exploring %s...\n", locName)

		for _, val := range response.PokemonEncounters {
			fmt.Printf("%v\n", val.Pokemon.Name)
		}
	}

	return nil

}

func commandCatch(c *config, pokeName string) error {

	url := "https://pokeapi.co/api/v2/pokemon/" + pokeName

	if val, ok := c.cache.Get(url); ok {

		var response pokeDetails
		if err := json.Unmarshal(val, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		fmt.Printf("Throwing a Pokeball at %s...\n", pokeName)

		if rand.Intn(response.BaseExperience) > 30 {
			fmt.Printf("%s escaped!\n", pokeName)
		} else {
			c.pokedex[pokeName] = response
			fmt.Printf("%s was caught!\n", pokeName)
			fmt.Printf("You may now inspect it with the inspect command.\n")
		}

	} else {

		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Error getting response:%w", err)
		}

		defer res.Body.Close()

		if res.StatusCode > 299 {
			return fmt.Errorf("Response failed: %v", res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("Error reading response: %w", err)
		}

		var response pokeDetails
		if err := json.Unmarshal(data, &response); err != nil {
			return fmt.Errorf("Error unmarshaling JSON")
		}

		fmt.Printf("Throwing a Pokeball at %s...\n", pokeName)

		if rand.Intn(response.BaseExperience) > 30 {
			fmt.Printf("%s escaped!\n", pokeName)
		} else {
			c.pokedex[pokeName] = response
			fmt.Printf("%s was caught!\n", pokeName)
			fmt.Printf("You may now inspect it with the inspect command.\n")
		}
	}

	return nil
}

func commandInspect(c *config, pokeName string) error {
	if _, ok := c.pokedex[pokeName]; !ok {
		fmt.Printf("you have not caught that pokemon\n")
	} else {
		pokeData := c.pokedex[pokeName]
		fmt.Printf("Name: %s\n", pokeName)
		fmt.Printf("Height: %v\n", pokeData.Height)
		fmt.Printf("Weight: %v\n", pokeData.Weight)
		fmt.Printf("Stats:\n")
		for _, stat := range pokeData.Stats {
			fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("Types:\n")
		for _, typ := range pokeData.Types {
			fmt.Printf(" - %v\n", typ.Type.Name)
		}
	}
	return nil
}

func commandPokedex(c *config, _ string) error {
	fmt.Printf("Your Pokedex:\n")
	for key, _ := range c.pokedex {
		fmt.Printf("%v\n", key)
	}

	return nil
}
