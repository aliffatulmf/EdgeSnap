package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

var choices = []string{"Backup", "Restore"}

type model struct {
	cursor int
	choice string
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			m.choice = choices[m.cursor]
			return m, tea.Quit
		case "up":
			m.cursor--
			if m.cursor < 0 {
				m.cursor = len(choices) - 1
			}
		case "down":
			m.cursor++
			if m.cursor >= len(choices) {
				m.cursor = 0
			}
		}
	}

	return m, nil
}

func (m *model) View() tea.View {
	s := strings.Builder{}
	s.Grow(200)

	s.WriteString("EdgeSnap\n")
	s.WriteString("────────\n\n")

	for i := range choices {
		if m.cursor == i {
			s.WriteString("  ▸ ")
			s.WriteString(choices[i])
			s.WriteString("  ←\n")
		} else {
			s.WriteString("    ")
			s.WriteString(choices[i])
			s.WriteString("\n")
		}
	}

	s.WriteString("\n────────\n")
	s.WriteString("  ↑↓ select · enter confirm · q quit\n")

	return tea.NewView(s.String())
}

func profileMove(old, new string) error {
	if err := os.Rename(old, new); err != nil {
		linkErr, match := errors.AsType[*os.LinkError](err)
		if match {
			return fmt.Errorf("link error: %w", linkErr)
		}
		return err
	}
	return nil
}

func edgeProfile(cacheDir, name string) (string, error) {
	if name == "" {
		return "", errors.New("profile name cannot be empty")
	}
	const prefix = `\Microsoft\Edge\`
	return cacheDir + prefix + name, nil
}

func errorExit(msg string, err error) {
	fmt.Println()
	fmt.Println("  ✕ Error")
	fmt.Println("  ───────")
	if err != nil {
		fmt.Printf("  %s: %v\n", msg, err)
	} else {
		fmt.Printf("  %s\n", msg)
	}
	fmt.Println()
	os.Exit(1)
}

func errorPermission(err error) {
	fmt.Println()
	fmt.Println("  ✕ Browser is still running")
	fmt.Println("  ──────────────────────────")
	fmt.Println("  Please close your browser first, then try again.")
	fmt.Println()
	os.Exit(1)
}

func handleProfileErr(err error) {
	if errors.Is(err, os.ErrPermission) {
		errorPermission(err)
	}
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println()
		fmt.Println("  ✕ Profile not found")
		fmt.Println("  ────────────────────")
		fmt.Println("  No backup found, or it has been moved.")
		fmt.Println()
		return
	}
	errorExit("Unexpected error", err)
}

func main() {
	p := tea.NewProgram(&model{})

	m, err := p.Run()
	if err != nil {
		errorExit("model error", err)
	}

	if m, ok := m.(*model); ok && m.choice != "" {
		fmt.Printf("\n  ▸ %s\n\n", m.choice)

		cacheDir, err := os.UserCacheDir()
		if err != nil {
			errorExit("cache dir", err)
		}

		profile, err := edgeProfile(cacheDir, "User Data")
		if err != nil {
			errorExit("edge profile", err)
		}

		profile2, err := edgeProfile(cacheDir, "User Data old")
		if err != nil {
			errorExit("edge profile", err)
		}

		var p1, p2 string
		switch m.choice {
		case "Backup":
			p1, p2 = profile, profile2
		case "Restore":
			p1, p2 = profile2, profile
		}
		if err := profileMove(p1, p2); err != nil {
			handleProfileErr(err)
		}
		fmt.Println("  ✓ Done!")
		fmt.Println()
	}
}
