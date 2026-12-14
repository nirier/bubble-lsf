package main

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type savedQuery struct {
	Name     string
	Fields   []string
	Resource string
}

type queryLibrary struct {
	items   [2][]savedQuery
	cursor  [2]int
	focused bool
	naming  bool
	name    textinput.Model
	loadErr error
}

func queryPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "bubble-lsf", "queries.json"), err
}

func (q *queryLibrary) load() error {
	path, err := queryPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var items [2][]savedQuery
	if err = json.Unmarshal(data, &items); err != nil {
		return err
	}
	q.items = items
	return nil
}

func (q *queryLibrary) save(p pane, item savedQuery) error {
	if q.loadErr != nil {
		return q.loadErr
	}
	if item.Name == "" {
		return errors.New("请输入查询名称")
	}
	for _, old := range q.items[p] {
		if old.Name == item.Name {
			return errors.New("查询名称已存在，请换一个名称")
		}
	}
	next := q.items
	next[p] = append(next[p], item)
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	path, err := queryPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".queries-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	q.items = next
	q.cursor[p] = len(next[p]) - 1
	return nil
}

func (m *model) startNaming() tea.Cmd {
	q := &m.queries
	q.naming = true
	q.name = textinput.New()
	q.name.Prompt = "另存为  "
	q.name.CharLimit = 64
	q.name.SetWidth(48)
	q.name.SetVirtualCursor(true)
	m.status = "输入查询名称"
	return q.name.Focus()
}

func (m *model) updateQueries(msg tea.Msg) tea.Cmd {
	q, p := &m.queries, m.pane
	key, ok := msg.(tea.KeyPressMsg)
	if ok && key.String() == "esc" {
		q.focused, q.naming = false, false
		m.status = m.listStatus()
		return nil
	}
	if q.naming {
		if ok && key.String() == "enter" {
			name := strings.TrimSpace(q.name.Value())
			if err := q.save(p, savedQuery{name, m.savedFields[p], m.resourceQueries[p]}); err != nil {
				m.status = err.Error()
				return nil
			}
			q.naming = false
			m.status = "已保存查询 · " + name
			return nil
		}
		var cmd tea.Cmd
		q.name, cmd = q.name.Update(msg)
		return cmd
	}
	if !ok {
		return nil
	}
	switch key.String() {
	case "b":
		q.focused = false
	case "up", "k":
		q.cursor[p] = max(0, q.cursor[p]-1)
	case "down", "j":
		q.cursor[p] = min(len(q.items[p])-1, q.cursor[p]+1)
	case "enter":
		return m.restoreQuery(q.items[p][q.cursor[p]])
	}
	return nil
}

func (m *model) restoreQuery(item savedQuery) tea.Cmd {
	requirement, err := selectionRequirement(item.Resource)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.openFilter()
	for i, f := range m.filterFields {
		f.input.Reset()
		if i < len(item.Fields) {
			f.input.SetValue(item.Fields[i])
		}
	}
	if err := m.applyFilter(); err != nil {
		m.cancelFilter()
		m.status = err.Error()
		return nil
	}
	m.queries.focused = false
	if m.resourceQueries[m.pane] != requirement || m.failed {
		m.resourceQueries[m.pane] = requirement
		return m.refresh()
	}
	return nil
}

const sidebarWidth = 22

func (m *model) listWidth() int {
	width := m.width - 4
	if len(m.queries.items[m.pane]) > 0 {
		width -= sidebarWidth
	}
	return width
}

func (m *model) querySidebar() string {
	q, p := &m.queries, m.pane
	lines := []string{accent.Render("已保存查询 [b]")}
	start := max(0, q.cursor[p]-(m.height-13))
	for i := start; i < min(len(q.items[p]), start+m.height-12); i++ {
		name := strings.Join(strings.Fields(safeText(q.items[p][i].Name)), " ")
		name = ansi.Truncate(name, sidebarWidth-5, "…")
		if q.focused && i == q.cursor[p] {
			name = accent.Reverse(true).Render("› " + name)
		} else {
			name = "  " + name
		}
		lines = append(lines, name)
	}
	return lipgloss.NewStyle().Width(sidebarWidth - 2).BorderRight(true).BorderStyle(lipgloss.NormalBorder()).MarginRight(1).Render(strings.Join(lines, "\n"))
}
