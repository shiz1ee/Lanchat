package main

import "charm.land/lipgloss/v2"

type theme struct {
	name, border, title, you, friend string
}

var themes = []theme{
	{"default", "63", "205", "86", "214"},
	{"matrix", "28", "46", "82", "34"},
	{"ocean", "31", "45", "117", "75"},
	{"sunset", "202", "208", "220", "203"},
}

var themeIndex = 0

func nextTheme() string {
	themeIndex = (themeIndex + 1) % len(themes)
	t := themes[themeIndex]
	boxStyle = boxStyle.BorderForeground(lipgloss.Color(t.border))
	titleStyle = titleStyle.Foreground(lipgloss.Color(t.title))
	youStyle = youStyle.Foreground(lipgloss.Color(t.you))
	friendStyle = friendStyle.Foreground(lipgloss.Color(t.friend))
	return t.name
}
