package game

import "fmt"

// Demo contains illustrative data only; it never represents a live daily puzzle.
func Demo() Result {
	samples := []struct {
		prompt  string
		answers []Answer
	}{
		{"Name a TV show that's rated 8.5+ on IMDb", []Answer{{"Dekalog", 3}, {"The Wire", 410}, {"Breaking Bad", 2200}}},
		{"Name a creature that lives in the deep ocean", []Answer{{"Dumbo octopus", 12}, {"Anglerfish", 1900}, {"Giant squid", 1400}}},
		{"Name an animal that produces its own light", []Answer{{"Atolla jellyfish", 4}, {"Firefly", 3100}}},
		{"Name a vehicle that doesn't travel on wheels", []Answer{{"Bathyscaphe", 2}, {"Hydrofoil", 9}, {"Boat", 2500}}},
		{"Name a word for a shade of blue", []Answer{{"Smalt", 5}, {"Navy", 2800}, {"Teal", 1500}}},
		{"Name a country that borders Greece or Austria", []Answer{{"Liechtenstein", 140}, {"Germany", 2600}}},
		{"Name a place deeper than 6,000 metres", []Answer{{"Challenger Deep", 900}, {"Puerto Rico Trench", 60}}},
	}
	r := Result{Date: "2026-10-21", DayNumber: 98, Demo: true}
	for i, s := range samples {
		round := Round{ID: fmt.Sprintf("p%d", i+1), Text: s.prompt, Options: s.answers}
		for _, a := range s.answers {
			round.Players += a.Players
		}
		sortRarest(round.Options)
		r.Prompts = append(r.Prompts, round)
	}
	return r
}
