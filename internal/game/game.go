package game

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Answer is one accepted answer and how many players have given it today.
type Answer struct {
	Answer  string `json:"answer"`
	Players int    `json:"players"`
}

type Round struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Options holds every accepted answer seen so far, rarest first.
	Options []Answer `json:"options"`
	// Players is the total number of answers given for this round.
	Players int `json:"players"`
}

type Result struct {
	Date      string     `json:"date"`
	DayNumber int        `json:"dayNumber"`
	ResetsAt  *time.Time `json:"resetsAt,omitempty"`
	AsOf      *time.Time `json:"asOf,omitempty"`
	Prompts   []Round    `json:"prompts"`
	Demo      bool       `json:"demo"`
}

// PlainLimit is how many options per round Plain prints.
const PlainLimit = 10

// Share returns the fraction of players who gave this answer.
func (r Round) Share(a Answer) float64 {
	if r.Players <= 0 {
		return 0
	}
	return float64(a.Players) / float64(r.Players)
}

// SafeText removes terminal controls from remote text without changing stored answers.
func SafeText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			if unicode.IsSpace(r) {
				return ' '
			}
			return -1
		}
		return r
	}, s)
}

func (r Result) Plain() string {
	var out strings.Builder
	if r.Demo {
		out.WriteString("DEMO — illustrative answers, not today's puzzle\n")
	} else {
		fmt.Fprintf(&out, "KRILLION · Dive #%d · %s\n", r.DayNumber, r.Date)
	}
	out.WriteString("Rarest accepted answers first, with how many players gave each.\n\n")
	for i, p := range r.Prompts {
		fmt.Fprintf(&out, "%d. %s  (%d answers, %d players)\n", i+1, SafeText(p.Text), len(p.Options), p.Players)
		for j, a := range p.Options {
			if j == PlainLimit {
				fmt.Fprintf(&out, "   … %d more\n", len(p.Options)-PlainLimit)
				break
			}
			fmt.Fprintf(&out, "   %-32s %s\n", SafeText(a.Answer), players(a.Players))
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func players(n int) string {
	if n == 1 {
		return "1 player"
	}
	return fmt.Sprintf("%d players", n)
}
