package main

import (
	"fmt"
	r "gof/v2/character"
)

func main() {
	r.InitializeRaces()
	fmt.Printf("Раса: %v\n", r.GetRaceByName("HuMan"))
}
