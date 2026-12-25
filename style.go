package main

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

var (
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(0, 1)
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	youStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("86"))
	friendStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

func (m model) chatView() string {
	title := titleStyle.Render("LANCHAT") + dimStyle.Render(fmt.Sprintf("  ping %s", m.ping.Round(time.Microsecond)))

	start := max(0, len(m.messages)-12)
	var lines []string
	for _, msg := range m.messages[start:] {
		switch {
		case strings.HasPrefix(msg, "you: "):
			lines = append(lines, youStyle.Render(m.myName+": "+strings.TrimPrefix(msg, "you: ")))
		case strings.HasPrefix(msg, "friend: "):
			lines = append(lines, friendStyle.Render(m.friendName+": "+strings.TrimPrefix(msg, "friend: ")))
		default:
			lines = append(lines, dimStyle.Render(msg))
		}
	}

	typing := ""
	if time.Now().Before(m.typingUntil) {
		typing = dimStyle.Render(m.friendName + " is typing...")
	}

	chat := boxStyle.Width(60).Render(strings.Join(lines, "\n"))
	input := boxStyle.Width(60).Render("> " + m.input + cursorChar(m.blink))
	return title + "\n" + chat + "\n" + typing + "\n" + input + "\n" + dimStyle.Render("/pong to play ● /theme for colors ● ctrl+c to quit")
}
