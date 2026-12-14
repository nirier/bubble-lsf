package main

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type detailSearch struct {
	input             textinput.Model
	editing, backward bool
	pattern           string
	matches           [][]int
	index             int
}

func (m *model) editSearch(msg tea.KeyPressMsg) tea.Cmd {
	s := &m.search
	switch msg.String() {
	case "esc", "enter":
		s.editing = false
		s.input.Blur()
		if msg.String() == "esc" {
			return nil
		}
		pattern := s.input.Value()
		if pattern == "" {
			m.nextMatch(s.input.Prompt == "?")
			return nil
		}
		re, err := regexp.Compile("(?m)" + pattern)
		if err != nil {
			m.status = err.Error()
			return nil
		}
		s.pattern = pattern
		s.backward = s.input.Prompt == "?"
		content := m.viewport.GetContent()
		s.matches = nil
		for _, pair := range re.FindAllStringIndex(content, -1) {
			if pair[0] != pair[1] {
				s.matches = append(s.matches, pair)
			}
		}
		m.viewport.ClearHighlights()
		s.index = -1
		origin := m.viewport.YOffset()
		if s.backward {
			origin += m.viewport.Height() - 1
		}
		rows := m.matchRows()
		for i, row := range rows {
			if s.backward && row <= origin {
				s.index = i
			}
			if !s.backward && row >= origin {
				s.index = i
				break
			}
		}
		m.showMatch(rows)
		return nil
	default:
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return cmd
	}
}

// Convert byte offsets to screen rows using the viewport's soft-wrap width.
func (m *model) matchRows() []int {
	matches := m.search.matches
	rows := make([]int, len(matches))
	width := max(1, m.viewport.Width())
	start, row, i := 0, 0, 0
	for line := range strings.SplitSeq(m.viewport.GetContent(), "\n") {
		if i == len(matches) {
			break
		}
		col, prev := 0, start
		for i < len(matches) && matches[i][0] <= start+len(line) {
			pos := matches[i][0]
			col += ansi.StringWidth(line[prev-start : pos-start])
			rows[i] = row + col/width
			prev = pos
			i++
		}
		row += max(1, (ansi.StringWidth(line)+width-1)/width)
		start += len(line) + 1
	}
	return rows
}

func (m *model) nextMatch(backward bool) {
	s := &m.search
	if s.pattern == "" {
		m.status = "请先用 / 或 ? 搜索"
		return
	}
	rows := m.matchRows()
	next := s.index + 1
	if backward {
		next = s.index - 1
	}
	if s.index < 0 || next < 0 || next >= len(rows) {
		m.status = "没有更多匹配"
		return
	}
	s.index = next
	m.showMatch(rows)
}

func (m *model) showMatch(rows []int) {
	s := &m.search
	if s.index < 0 {
		m.status = "未找到匹配 " + s.pattern
		return
	}
	m.viewport.SetHighlights(s.matches[s.index : s.index+1])
	m.viewport.SetYOffset(rows[s.index])
	m.status = fmt.Sprintf("%d/%d  %s%s", s.index+1, len(rows), map[bool]string{true: "?", false: "/"}[s.backward], s.pattern)
}
