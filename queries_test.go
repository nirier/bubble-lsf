package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestSavedQuerySidebar(t *testing.T) {
	dir := t.TempDir()
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(key, dir)
	}
	m := loadedModel(t)
	press(m, '/')
	press(m, tea.KeyTab)
	m.Update(tea.PasteMsg{Content: "CpT02"})
	press(m, tea.KeyEnter)
	save := func(name string) {
		m.Update(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
		m.Update(tea.PasteMsg{Content: name})
		press(m, tea.KeyEnter)
	}
	save("常用主机")
	save("常用主机")
	if !m.queries.naming || !strings.Contains(m.status, "已存在") {
		t.Fatal(m.status)
	}
	press(m, tea.KeyEscape)
	m = loadedModel(t)
	m.Update(tea.WindowSizeMsg{Width: 76, Height: 22})
	view := m.View().Content
	if !strings.Contains(view, "常用主机") || lipgloss.Width(view) > 76 || lipgloss.Height(view) > 22 {
		t.Fatalf("%dx%d\n%s", lipgloss.Width(view), lipgloss.Height(view), view)
	}
	press(m, 'b')
	press(m, tea.KeyEnter)
	if m.selectedID() != "compute-02.example.test" || len(m.table.Rows()) != 1 {
		t.Fatal(m.status)
	}
	press(m, '/')
	if m.filterFields[1].input.Value() != "CpT02" {
		t.Fatal("lost host field")
	}
	press(m, tea.KeyEscape)
	m.resourceQueries[hostsPane] = "select[ncpus>=16]"
	save("多核")
	m = loadedModel(t)
	press(m, 'b')
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if !m.loading || m.resourceQueries[hostsPane] != "select[ncpus>=16]" {
		t.Fatal(m.status)
	}
	press(m, '2')
	if strings.Contains(m.View().Content, "常用主机") {
		t.Fatal("host query in jobs")
	}
	save("常用主机")
	if m.queries.naming || len(m.queries.items[jobsPane]) != 1 {
		t.Fatal(m.status)
	}
}
