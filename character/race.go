package race

import (
	"maps"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

type Race struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Stats       struct {
		Health      int16 `yaml:"base_health"`
		BaseAttack  int16 `yaml:"base_attack"`
		BaseDefense int16 `yaml:"base_defense"`
		Luck        int8  `yaml:"base_luck"`
		CritChance  int8  `yaml:"base_crit_chance"`
	} `yaml:"stats"`
}

var races = make(map[string]Race, 4)

func InitializeRaces() {
	cfg := struct {
		Race map[string]Race `yaml:"race"`
	}{}

	data, err := os.ReadFile("configs/races.yml")

	if err != nil {
		panic(err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		panic(err)
	}

	maps.Copy(races, cfg.Race)
}

func GetRaceByName(name string) Race {
	name = strings.ToLower(name)
	if race, exists := races[name]; exists {
		return race
	}

	panic("Unknown race!")
}
