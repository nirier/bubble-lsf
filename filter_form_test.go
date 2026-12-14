package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFilterFormDraft(t *testing.T) {
	m := loadedModel(t)
	press(m, '/')
	press(m, tea.KeyTab)
	m.Update(tea.PasteMsg{Content: "CpT02"})
	if !strings.Contains(m.filterPreview(), "匹配 1 / 2") || len(m.table.Rows()) != 2 {
		t.Fatal(m.filterPreview())
	}
	press(m, tea.KeyEnter)
	if m.selectedID() != "compute-02.example.test" || len(m.table.Rows()) != 1 {
		t.Fatal(m.filterQuery)
	}
	press(m, '/')
	m.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	press(m, tea.KeyEscape)
	press(m, '/')
	if m.filterFields[1].input.Value() != "CpT02" {
		t.Fatal("cancel lost saved host")
	}
	m.Update(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	press(m, tea.KeyEnter)
	if len(m.table.Rows()) != 2 {
		t.Fatal("clear failed")
	}
}

func TestJobFormFuzzy(t *testing.T) {
	m := loadedModel(t)
	press(m, tea.KeyTab)
	jobs, _ := parseJobs(resourceJobsFixture)
	m.Update(listMsg{request: m.request, pane: jobsPane, jobs: jobs})
	press(m, '/')
	m.Update(tea.PasteMsg{Content: "status=RUN"})
	press(m, tea.KeyTab)
	press(m, tea.KeyTab)
	m.Update(tea.PasteMsg{Content: "prl jb"})
	press(m, tea.KeyEnter)
	if len(m.table.Rows()) != 1 || m.selectedID() != "42" {
		t.Fatal(m.jobQuery)
	}
	for query, want := range map[string]bool{"测AB": true, "name~测b": true, "name:测b": false, "name~b测": false} {
		filters, err := compileJobFilter(query)
		if err != nil || matchesJob(job{name: "测试A-B"}, filters) != want {
			t.Errorf("%s: %v", query, err)
		}
	}
}
