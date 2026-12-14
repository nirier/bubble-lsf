package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The query compiler lowercases the pattern once for all rows.
func fuzzyMatch(raw, pattern string) bool {
	for _, r := range raw {
		if pattern == "" {
			return true
		}
		next, n := utf8.DecodeRuneInString(pattern)
		if unicode.ToLower(r) == next {
			pattern = pattern[n:]
		}
	}
	return pattern == ""
}

type filterField struct {
	prefix string
	input  *textinput.Model
}

func (m *model) openFilter() tea.Cmd {
	m.filtering = true
	m.filterRow, m.completionIndex = 0, 0
	m.filterFields = []filterField{{"", m.activeFilterInput()}}
	add := func(prefix, label, hint string) {
		input := textinput.New()
		input.Prompt = label + "  "
		input.Placeholder = hint
		input.SetVirtualCursor(true)
		input.SetWidth(max(10, m.width-20))
		if saved := m.savedFields[m.pane]; len(saved) > len(m.filterFields) {
			input.SetValue(saved[len(m.filterFields)])
		}
		m.filterFields = append(m.filterFields, filterField{prefix, &input})
	}
	if m.pane == jobsPane {
		add("id~", "作业 ID ", "42")
		add("name~", "作业名称", "train")
		add("user~", "用户    ", "alice")
	}
	add("host~", "主机    ", "cpt01 → compute-01")
	add("queue~", "队列    ", "nml → normal")
	if m.pane == hostsPane {
		add("status~", "状态    ", "ok")
		add("cpu>=", "最少 CPU", "16")
		add("memory>=", "最小内存", "64G")
		add("group~", "主机组  ", "gpu")
	} else {
		add("status~", "状态    ", "RUN")
	}
	m.status = "搜索行支持 AND / OR / NOT 和括号 · queue=a OR queue=b"
	return m.activeFilterInput().Focus()
}

func (m *model) cancelFilter() {
	if !m.filtering {
		return
	}
	m.filterFields[m.filterRow].input.Blur()
	input := m.activeFilterInput()
	input.Reset()
	if saved := m.savedFields[m.pane]; len(saved) > 0 {
		input.SetValue(saved[0])
	}
	m.filtering = false
	m.status = m.listStatus()
}

func (m *model) formQuery() string {
	var terms []string
	for _, f := range m.filterFields {
		value := strings.TrimSpace(f.input.Value())
		if value == "" {
			continue
		}
		if f.prefix != "" {
			value = f.prefix + `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value) + `"`
		}
		terms = append(terms, value)
	}
	if len(terms) > 1 && strings.TrimSpace(m.filterFields[0].input.Value()) != "" {
		terms[0] = "(" + terms[0] + ")"
	}
	return strings.Join(terms, " ")
}

func (m *model) updateFilter(msg tea.Msg) tea.Cmd {
	input := m.filterFields[m.filterRow].input
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "tab", "shift+tab":
			input.Blur()
			delta := 1
			if key.String() == "shift+tab" {
				delta = -1
			}
			n := len(m.filterFields)
			m.filterRow = (m.filterRow + delta + n) % n
			m.completionIndex = 0
			return m.filterFields[m.filterRow].input.Focus()
		case "ctrl+r":
			for _, f := range m.filterFields {
				f.input.Reset()
			}
			m.completionIndex = 0
			return nil
		case "ctrl+space", "ctrl+@", "up", "down":
			if m.filterRow == 0 {
				k := key.String()
				if strings.HasPrefix(k, "ctrl+") {
					k = "tab"
				}
				m.completeKey(k, input, false)
			}
			return nil
		case "esc":
			m.cancelFilter()
			return nil
		case "enter":
			if err := m.applyFilter(); err != nil {
				m.status = err.Error()
			}
			return nil
		}
	}
	var cmd tea.Cmd
	*input, cmd = input.Update(msg)
	m.completionIndex = 0
	return cmd
}

func (m *model) applyFilter() error {
	query := m.formQuery()
	selected := m.selectedID()
	if m.pane == jobsPane {
		predicates, err := compileJobFilter(query)
		if err != nil {
			return err
		}
		m.jobFilters, m.jobQuery = predicates, query
		if !m.loading {
			m.rebuildJobs(selected)
		}
	} else {
		predicates, err := compileHostFilter(query, m.filterHosts()...)
		if err != nil {
			return err
		}
		m.filters, m.filterQuery = predicates, query
		if !m.loading {
			m.rebuildHosts(selected)
		}
	}
	saved := make([]string, len(m.filterFields))
	for i, f := range m.filterFields {
		saved[i] = f.input.Value()
	}
	m.savedFields[m.pane] = saved
	m.filterFields[m.filterRow].input.Blur()
	m.filtering = false
	return nil
}

func (m *model) filterPreview() string {
	query := m.formQuery()
	count, total := 0, len(m.hosts)
	var samples []string
	record := func(name string) {
		count++
		if len(samples) < 3 {
			samples = append(samples, name)
		}
	}
	if m.pane == jobsPane {
		total = len(m.jobs)
		filters, err := compileJobFilter(query)
		if err != nil {
			return err.Error()
		}
		for _, j := range m.jobs {
			if matchesJob(j, filters) {
				record(j.id + " " + j.name)
			}
		}
	} else {
		filters, err := compileHostFilter(query, m.filterHosts()...)
		if err != nil {
			return err.Error()
		}
		for _, h := range m.hosts {
			if matchesHost(h, filters) {
				record(h.name)
			}
		}
	}
	return fmt.Sprintf("匹配 %d / %d   %s", count, total, strings.Join(samples, " · "))
}

func (m *model) filterEditorView() string {
	lines := []string{accent.Render(ansi.Truncate(safeText(m.filterPreview()), m.width-4, "…"))}
	for i, f := range m.filterFields {
		marker := "  "
		if i == m.filterRow {
			marker = accent.Render("> ")
		}
		lines = append(lines, marker+f.input.View())
	}
	if m.filterRow == 0 {
		lines = append(lines, strings.Split(m.suggestionView(*m.activeFilterInput(), false), "\n")...)
	}
	lines = lines[:min(len(lines), m.height-9)]
	for i, line := range lines {
		lines[i] = ansi.Cut(line, 0, m.width-4)
	}
	return strings.Join(lines, "\n")
}
