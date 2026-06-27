package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/ize-302/systemd-tui/internal"
)

func checkErr(e error) {
	if e != nil {
		panic(e)
	}
}

var baseStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))

type model struct {
	table table.Model
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		case "enter":
			return m, tea.Batch(
				tea.Printf("Let's go to %s!", m.table.SelectedRow()[1]),
			)
		}
	}
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	return tea.NewView(baseStyle.Render(m.table.View()) + "\n  " + m.table.HelpView() + "\n")
}

func main() {
	cmdStruct := exec.Command("/bin/sh", "./script.sh")
	out, err := cmdStruct.Output()
	checkErr(err)

	tmpFile, err := os.CreateTemp("", "tmpFile")
	checkErr(err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write(out)
	checkErr(err)

	tmpDir, err := os.MkdirTemp("", "tmpDir")
	checkErr(err)

	defer os.RemoveAll(tmpDir)

	fname := filepath.Join(tmpDir, "file")
	err = os.WriteFile(fname, out, 0o666)
	checkErr(err)

	// handle table

	columns := []table.Column{
		{Title: "Unit", Width: 40},
		{Title: "Load", Width: 10},
		{Title: "Active", Width: 10},
		{Title: "Sub", Width: 10},
		{Title: "Description", Width: 90},
	}
	rows := []table.Row{}

	units, err := internal.ExtractUnits(tmpFile)
	for _, u := range units {
		row := table.Row{u.Name, string(u.Load), string(u.Active), string(u.Sub), u.Description}
		rows = append(rows, row)
	}
	checkErr(err)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(35),
		table.WithWidth(160),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	m := model{t}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}

	fmt.Println("units count: ", len(units))
}
