package main

import tea "charm.land/bubbletea/v2"

type menu struct {
	step       int
	cursor     int
	name, addr string
	done       bool
	blink      bool
}

func (m menu) Init() tea.Cmd { return nil }

func (m menu) mode() string {
	if m.cursor == 1 {
		return "join"
	}
	return "host"
}

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(blinkMsg); ok {
		m.blink = !m.blink
		return m, blinkTick()
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "ctrl+c", "esc":
		return m, tea.Quit
	case "up":
		if m.step == 0 {
			m.cursor = 0
		}
	case "down":
		if m.step == 0 {
			m.cursor = 1
		}
	case "enter":
		if m.step == 0 || (m.step == 1 && m.cursor == 1) {
			m.step++
		} else {
			m.done = true
			return m, tea.Quit
		}
	case "backspace":
		if m.step == 1 {
			r := []rune(m.name)
			if len(r) > 0 {
				end := len(r) - 1
				m.name = string(r[:end])
			}
		}
		if m.step == 2 {
			r := []rune(m.addr)
			if len(r) > 0 {
				end := len(r) - 1
				m.addr = string(r[:end])
			}
		}
	default:
		if m.step == 1 {
			m.name += key.Text
		}
		if m.step == 2 {
			m.addr += key.Text
		}
	}
	return m, nil
}

func (m menu) View() tea.View {
	var s string
	switch m.step {
	case 0:
		a, b := "> Host a chat", " Join a chat"
		if m.cursor == 1 {
			a, b = " Host a chat", "> Join a chat"
		}
		s = a + "\n" + b
	case 1:
		s = "Your name: " + m.name + cursorChar(m.blink)
	case 2:
		s = "Host IP (empty = auto find): " + m.addr + cursorChar(m.blink)
	}
	v := tea.NewView(titleStyle.Render("LANCHAT") + "\n" + boxStyle.Width(50).Render(s) +
		"\n" + dimStyle.Render("enter to continue, esc to quit"))
	v.AltScreen = true
	return v
}
