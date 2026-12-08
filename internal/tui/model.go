package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"krillion-solver/internal/clipboard"
	"krillion-solver/internal/game"
)

type loaded struct {
	result game.Result
	err    error
}
type tick time.Time
type copied struct{ err error }

type Model struct {
	load           func() (game.Result, error)
	result         game.Result
	err            error
	loading, demo  bool
	width, height  int
	selected, pick int
	scroll, frame  int
	notice         string
	noticeUntil    time.Time
	copy           func(string) error
}

func New(load func() (game.Result, error), demo bool) Model {
	return Model{load: load, copy: clipboard.Copy, loading: true, demo: demo, width: 100, height: 32}
}

func (m Model) Failed() bool { return m.err != nil }

func (m Model) fetch() tea.Msg {
	r, err := m.load()
	return loaded{r, err}
}

func (m Model) pulse() tea.Cmd {
	interval := time.Second
	if m.loading {
		interval = 150 * time.Millisecond
	}
	return tea.Tick(interval, func(at time.Time) tea.Msg { return tick(at) })
}

func (m Model) Init() tea.Cmd { return tea.Batch(m.fetch, m.pulse()) }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.scroll = 0
	case loaded:
		m.loading, m.err = false, msg.err
		if msg.err == nil {
			m.result = msg.result
			m.selected, m.pick, m.scroll = 0, 0, 0
		}
	case copied:
		if msg.err != nil {
			m.notice = "Copy failed: " + msg.err.Error()
		} else {
			m.notice = "Copied to clipboard"
		}
		m.noticeUntil = time.Now().Add(5 * time.Second)
	case tick:
		m.frame++
		if time.Now().After(m.noticeUntil) {
			m.notice = ""
		}
		return m, m.pulse()
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "r":
			if !m.loading {
				m.loading, m.err, m.notice = true, nil, ""
				return m, m.fetch
			}
		}
		if m.loading || m.err != nil || len(m.result.Prompts) == 0 {
			return m, nil
		}
		previous := m.selected
		switch key {
		case "down", "j", "tab":
			m.selected = (m.selected + 1) % len(m.result.Prompts)
		case "up", "k", "shift+tab":
			m.selected = (m.selected + len(m.result.Prompts) - 1) % len(m.result.Prompts)
		case "1", "2", "3", "4", "5", "6", "7":
			m.selected = int(key[0] - '1')
		case "left", "h", "right", "l":
			count := len(m.result.Prompts[m.selected].Options)
			if count == 0 {
				return m, nil
			}
			delta := 1
			if key == "left" || key == "h" {
				delta = -1
			}
			m.pick = (m.pick + count + delta) % count
			m.scroll = 0
		case "pgdown", "ctrl+d":
			m.pick = max(0, min(len(m.result.Prompts[m.selected].Options)-1, m.pick+10))
		case "pgup", "ctrl+u":
			m.pick = max(0, m.pick-10)
		case "c", "a":
			options := m.result.Prompts[m.selected].Options
			if key == "c" && len(options) == 0 {
				return m, nil
			}
			text := m.result.Plain()
			if key == "c" {
				text = options[m.pick].Answer
			}
			text = game.SafeText(text)
			return m, m.copyText(text)
		}
		if m.selected != previous {
			m.pick, m.scroll = 0, 0
		}
	}
	return m, nil
}

func (m Model) copyText(text string) tea.Cmd {
	return func() tea.Msg { return copied{err: m.copy(text)} }
}

func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.BackgroundColor = ocean
	v.ForegroundColor = pearl
	v.WindowTitle = "Krillion Solver"
	return v
}

func (m Model) render() string {
	if m.width < 42 || m.height < 20 {
		return ansi.Truncate("KRILLION · resize to 42 × 20 · q quit", max(1, m.width), "")
	}
	w := min(112, m.width-4)
	header := m.header(w)
	footer := m.footer(w)
	bodyHeight := max(5, m.height-lipgloss.Height(header)-lipgloss.Height(footer)-4)
	var body string
	switch {
	case m.loading:
		frames := []string{"·     ", "° ·   ", "◦ ° · ", "○ ◦ ° ", "◦ ○ ◦ ", "° ◦ ○ "}
		bubble := ink(cyan).Render(frames[m.frame%len(frames)])
		content := bubble + "\n\n" + ink(pearl).Bold(true).Render("Descending into today's dive…") + "\n\n" + ink(muted).Render("Following the current. Finding the gold.")
		body = lipgloss.Place(w, bodyHeight, lipgloss.Center, lipgloss.Center, content)
	case m.err != nil:
		content := ink(coral).Bold(true).Render("The current got away.") + "\n\n" + ink(pearl).Width(w-8).Render(game.SafeText(m.err.Error())) + "\n\n" + ink(muted).Render("r retry   ·   q surface")
		body = lipgloss.Place(w, bodyHeight, lipgloss.Center, lipgloss.Center, content)
	default:
		if w >= 88 && bodyHeight >= 17 {
			leftWidth := 39
			list := panel(m.roundList(leftWidth-4, bodyHeight-4 < 22), leftWidth, bodyHeight, line)
			rightWidth := w - leftWidth - 2
			detail := panel(m.detail(rightWidth-4, bodyHeight-4), rightWidth, bodyHeight, gold)
			body = lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", detail)
		} else {
			// Compact terminals keep the selected answer visible and every round reachable.
			strip := m.roundTabs(w)
			box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(gold).
				Padding(0, 1).Width(w).Height(bodyHeight - 2).MaxHeight(bodyHeight - 2)
			body = strip + "\n" + box.Render(m.detail(w-4, bodyHeight-4))
		}
	}
	content := header + "\n\n" + body + "\n\n" + footer
	return lipgloss.NewStyle().Padding(0, 2).Render(content)
}

func (m Model) header(w int) string {
	title := ink(coral).Bold(true).Render("KRILLION SOLVER")
	if m.height >= 32 && w >= 88 {
		title = ink(coral).Bold(true).Render(asciiLogo)
	}
	meta := "7 prompts. The rarest answers players have found."
	if !m.loading && m.err == nil && len(m.result.Prompts) > 0 {
		meta = fmt.Sprintf("DIVE %03d  /  %s  /  rarest answers first", m.result.DayNumber, m.result.Date)
		if m.result.AsOf != nil {
			meta += "  /  as of " + m.result.AsOf.Local().Format("3:04 PM")
		}
		if m.demo {
			meta = "ILLUSTRATIVE ANSWERS / not today's puzzle"
		}
	}
	return title + "\n" + ink(line).Render(strings.Repeat("─", w)) + "\n" + ink(muted).Render(ansi.Truncate(meta, w, "…"))
}

func (m Model) roundList(w int, compact bool) string {
	var rows []string
	rows = append(rows, ink(muted).Render("THE CATCH"), "")
	for i, round := range m.result.Prompts {
		color := muted
		marker := " "
		if i == m.selected {
			color, marker = gold, "›"
		}
		name := "no answers yet"
		if len(round.Options) > 0 {
			name = game.SafeText(round.Options[0].Answer)
		}
		row := ink(color).Bold(i == m.selected).Render(fmt.Sprintf("%s %02d  %s", marker, i+1, ansi.Truncate(name, w-7, "…")))
		rows = append(rows, row)
		if !compact {
			rows = append(rows, "     "+ink(muted).Render(ansi.Truncate(game.SafeText(round.Text), w-5, "…")))
		}
		if !compact && i < len(m.result.Prompts)-1 {
			rows = append(rows, "")
		}
	}
	return strings.Join(rows, "\n")
}

func (m Model) roundTabs(w int) string {
	var tabs []string
	for i := range m.result.Prompts {
		style := ink(muted)
		if i == m.selected {
			style = ink(gold).Bold(true)
		}
		tabs = append(tabs, style.Render(fmt.Sprintf(" %d ", i+1)))
	}
	p := m.result.Prompts[m.selected]
	return between(strings.Join(tabs, " "), ink(gold).Render(fmt.Sprintf("%d options", len(p.Options))), w)
}

func (m Model) detail(w, h int) string {
	p := m.result.Prompts[m.selected]
	var parts []string
	parts = append(parts, between(ink(cyan).Render(fmt.Sprintf("ROUND %02d / 07", m.selected+1)), ink(gold).Bold(true).Render(fmt.Sprintf("%s players", comma(p.Players))), w), "")
	if h < 12 {
		// Compact: one header line, then the list.
		parts = []string{between(ink(cyan).Render(fmt.Sprintf("ROUND %02d", m.selected+1)), ink(muted).Render(ansi.Truncate(game.SafeText(p.Text), max(1, w-10), "…")), w)}
	} else {
		parts = append(parts, ink(pearl).Bold(true).Width(w).Render(game.SafeText(p.Text)), "", ink(gold).Render("◆ RAREST FIRST  ·  ← / → pick  ·  c copy"), "")
	}
	if len(p.Options) == 0 {
		parts = append(parts, ink(muted).Width(w).Render("Nobody has answered this round yet. Press r to refresh."))
	}
	// Keep the picked option on screen as it moves down the list.
	listRows := max(1, h-lipgloss.Height(strings.Join(parts, "\n"))-1)
	first := 0
	if m.pick >= listRows {
		first = m.pick - listRows + 1
	}
	for i := first; i < len(p.Options) && i < first+listRows; i++ {
		a := p.Options[i]
		count := fmt.Sprintf("%s · %.2f%%", comma(a.Players), 100*p.Share(a))
		style, marker := ink(pearl), "  "
		if i == m.pick {
			style, marker = ink(gold).Bold(true), "› "
		}
		name := ansi.Truncate(marker+game.SafeText(a.Answer), max(1, w-lipgloss.Width(count)-2), "…")
		parts = append(parts, between(style.Render(name), ink(muted).Render(count), w))
	}
	if len(p.Options) > 0 {
		parts = append(parts, ink(muted).Render(fmt.Sprintf("%d of %d", m.pick+1, len(p.Options))))
	}
	if m.demo {
		parts = append(parts, ink(coral).Width(w).Render("Demo only. Counts here are illustrative."))
	}
	return strings.Join(parts, "\n")
}

func (m Model) footer(w int) string {
	stat := "Loading today's answers"
	if !m.loading && m.err == nil && len(m.result.Prompts) > 0 {
		stat = "Rare answers score big · counts refresh with r"
	}
	reset := ""
	if m.result.ResetsAt != nil && !m.demo {
		remaining := time.Until(*m.result.ResetsAt)
		if remaining > 0 {
			h := int(remaining.Hours())
			minutes := int(remaining.Minutes()) % 60
			reset = fmt.Sprintf("resets in %02dh %02dm", h, minutes)
		} else {
			reset = "new dive available · r refresh"
		}
	}
	keys := "↑↓/jk round · c copy · r refresh · q quit"
	if w >= 88 {
		keys = "↑↓ / jk / 1–7 round   ←→ pick answer   c copy   a copy all   r refresh   q quit"
	}
	if m.notice != "" {
		keys = m.notice
	}
	return between(ink(cyan).Render(stat), ink(muted).Render(reset), w) + "\n\n" + ink(muted).Render(ansi.Truncate(keys, w, "…"))
}
