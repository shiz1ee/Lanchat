package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	messages []string
	input    string
	conn     net.Conn
	reader   *bufio.Reader
}

func (m model) Init() tea.Cmd {
	return waitForMessage(m.reader)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case incomingMsg:
		m.messages = append(m.messages, "friend: "+string(msg))
		return m, waitForMessage(m.reader)
	case disconnectedMsg:
		m.messages = append(m.messages, "-- disconnected --")
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if m.input != "" {
				fmt.Fprintln(m.conn, m.input)
				m.messages = append(m.messages, "you: "+m.input)
				m.input = ""
			}
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		default:
			m.input += msg.Text
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	s := strings.Join(m.messages, "\n")
	s += "\n\n> " + m.input
	return tea.NewView(s)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("use: go run . hose OR go run . join")
		return
	}
	addr := "localhost"
	if len(os.Args) > 2 {
		addr = os.Args[2]
	}
	conn, err := connect(os.Args[1], addr)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer conn.Close()
	if _, err := tea.NewProgram(model{conn: conn, reader: bufio.NewReader(conn)}).Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
