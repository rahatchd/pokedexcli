package pokeapi

type Explore struct {
	EncounterMethodRates []struct {
		EncounterMethod NamedResource `json:"encounter_method"`
		VersionDetails  []struct {
			Rate    int     `json:"rate"`
			Version NamedResource `json:"version"`
		}
	} `json:"encounter_method_rates"`
	GameIndex int     `json:"game_index"`
	Id        int     `json:"id"`
	Location  NamedResource `json:"location"`
	Name      string  `json:"name"`
	Names     []struct {
		Language NamedResource `json:"language"`
		Name     string  `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon        NamedResource `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int       `json:"chance"`
				ConditionValues []NamedResource `json:"condition_values"`
				MaxLevel        int       `json:"max_level"`
				Method          NamedResource   `json:"method"`
				MinLevel        int       `json:"min_level"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type LocationArea struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		Stat     NamedResource `json:"stat"`
		Effort   int           `json:"effort"`
		BaseStat int           `json:"base_stat"`
	} `json:"stats"`
	Types []struct {
		Slot int           `json:"slot"`
		Type NamedResource `json:"type"`
	} `json:"types"`
}
