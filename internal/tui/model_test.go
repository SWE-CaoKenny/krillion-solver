package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"krillion-solver/internal/game"
)

func ready() Model {
	m := New(func() (game.Result, error) { return game.Demo(), nil }, true)
	m.loading, m.result = false, game.Demo()
	return m
}

func TestLayoutsFitAndShowWinner(t *testing.T) {
	for _, size := range [][2]int{{112, 36}, {100, 32}, {80, 24}, {44, 20}, {160, 48}, {30, 10}} {
		m := ready()
		m.width, m.height = size[0], size[1]
		view := m.View().Content
		if lipgloss.Width(view) > m.width || lipgloss.Height(view) > m.height {
			t.Errorf("layout %dx%d overflow: %dx%d\n%s", m.width, m.height, lipgloss.Width(view), lipgloss.Height(view), ansi.Strip(view))
		}
		if m.width >= 42 && m.height >= 20 && !strings.Contains(view, "Dekalog") {
			t.Errorf("winner missing at %dx%d", m.width, m.height)
		}
	}
}

func TestRoundAndAlternateNavigation(t *testing.T) {
	m := ready()
	next, _ := m.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
	m = next.(Model)
	if m.selected != 3 {
		t.Fatal("number key did not select round four")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = next.(Model)
	if m.pick != 1 || !strings.Contains(m.View().Content, "Hydrofoil") {
		t.Fatal("alternate answer was not selected")
	}
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(Model)
	if m.selected != 4 || m.pick != 0 {
		t.Fatal("changing rounds must reset alternate selection")
	}
}

func TestCopyReportsResult(t *testing.T) {
	m := ready()
	var copiedText string
	m.copy = func(text string) error { copiedText = text; return nil }
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	if cmd == nil || copiedText != "" {
		t.Fatal("copy should run without a confirmation step")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if copiedText != "Dekalog" || m.notice != "Copied to clipboard" {
		t.Fatalf("copy result was not confirmed: %q, %q", copiedText, m.notice)
	}
	next, cmd = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("copy all should run")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if !strings.Contains(copiedText, "Hydrofoil") {
		t.Fatal("copy all omitted alternate answers")
	}
}

func TestCopyFailureIsVisible(t *testing.T) {
	m := ready()
	m.copy = func(string) error { return errors.New("clipboard unavailable") }
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.notice != "Copy failed: clipboard unavailable" {
		t.Fatalf("copy failure was hidden: %q", m.notice)
	}
}

func TestHeaderFits(t *testing.T) {
	if lipgloss.Width(asciiLogo) > 88 {
		t.Fatal("ASCII logo exceeds wide layout")
	}
	m := ready()
	m.width, m.height = 44, 20
	if !strings.Contains(ansi.Strip(m.View().Content), "KRILLION SOLVER") {
		t.Fatal("compact layout hides the title")
	}
}

func TestEmptyRoundIsSafe(t *testing.T) {
	m := ready()
	m.result.Prompts[0].Options = nil
	m.result.Prompts[0].Players = 0
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyRight}, {Code: 'c', Text: "c"}, {Code: tea.KeyPgDown}} {
		next, _ := m.Update(key)
		m = next.(Model)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "Nobody has answered") {
		t.Fatal("empty round message missing")
	}
}

func TestLongListKeepsPickVisible(t *testing.T) {
	m := ready()
	m.width, m.height = 100, 32
	var many []game.Answer
	for i := 0; i < 60; i++ {
		many = append(many, game.Answer{Answer: "Answer " + string(rune('A'+i%26)) + string(rune('a'+i/26)), Players: i + 1})
	}
	m.result.Prompts[0].Options = many
	for i := 0; i < 4; i++ {
		next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyPgDown})
		m = next.(Model)
	}
	if m.pick != 40 || !strings.Contains(m.View().Content, many[40].Answer) {
		t.Fatalf("picked option scrolled off screen: pick=%d", m.pick)
	}
}
