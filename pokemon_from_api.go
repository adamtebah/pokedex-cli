package main

import (
	"sort"

	"github.com/adamtebah/pokedexcli/internal/pokeapi"
)

// statPrintOrder matches the guide example ordering for inspect output.
var statPrintOrder = []string{
	"hp",
	"attack",
	"defense",
	"special-attack",
	"special-defense",
	"speed",
}

// pokedexPokemonFromAPI builds a local Pokédex entry from a PokéAPI Pokémon payload.
func pokedexPokemonFromAPI(r pokeapi.RespPokemon) Pokemon {
	byStat := make(map[string]int, len(r.Stats))
	for _, s := range r.Stats {
		byStat[s.Stat.Name] = s.BaseStat
	}
	stats := make([]PokemonStat, 0, len(statPrintOrder))
	for _, name := range statPrintOrder {
		if base, ok := byStat[name]; ok {
			stats = append(stats, PokemonStat{Name: name, Base: base})
			delete(byStat, name)
		}
	}
	for name, base := range byStat {
		stats = append(stats, PokemonStat{Name: name, Base: base})
	}

	typeSlots := make([]struct {
		slot int
		name string
	}, len(r.Types))
	for i, t := range r.Types {
		typeSlots[i].slot = t.Slot
		typeSlots[i].name = t.Type.Name
	}
	sort.Slice(typeSlots, func(i, j int) bool {
		return typeSlots[i].slot < typeSlots[j].slot
	})
	types := make([]string, len(typeSlots))
	for i, ts := range typeSlots {
		types[i] = ts.name
	}

	return Pokemon{
		Name:           r.Name,
		BaseExperience: r.BaseExperience,
		Height:         r.Height,
		Weight:         r.Weight,
		Stats:          stats,
		Types:          types,
	}
}
