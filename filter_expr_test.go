package main

import "testing"

func TestBooleanFilters(t *testing.T) {
	h := host{queues: []string{"a", "c"}, status: "ok", name: "a OR (b && c)"}
	j := job{queue: "b", status: "RUN", name: h.name}
	for _, tc := range []struct {
		q         string
		host, job bool
	}{
		{"queue=a OR queue=b", true, true},
		{"queue=a AND queue=c", true, false},
		{"queue=a or queue=b status=ok", true, false},
		{"(queue=a||queue=b)&&!status=ok", false, true},
		{"NOT (queue=a OR queue=b)", false, false},
		{"queue!=b AND NOT queue=x", true, false},
		{"queue=x || queue=y || queue=z", false, false},
		{`name="a OR (b && c)"`, true, true},
	} {
		hf, err := compileHostFilter(tc.q)
		if err != nil || matchesHost(h, hf) != tc.host {
			t.Errorf("host %q: %v", tc.q, err)
		}
		jf, err := compileJobFilter(tc.q)
		if err != nil || matchesJob(j, jf) != tc.job {
			t.Errorf("job %q: %v", tc.q, err)
		}
	}
}

func TestInvalidBooleanFilters(t *testing.T) {
	for _, q := range []string{"OR queue=a", "queue=a AND", "NOT", "()", "(queue=a", "queue=a)", "a || && b", "a | b", "queue=a OR bogus=x"} {
		if _, err := compileHostFilter(q); err == nil {
			t.Errorf("host accepted %q", q)
		}
		if _, err := compileJobFilter(q); err == nil {
			t.Errorf("job accepted %q", q)
		}
	}
}

func TestSearchAlternativesRespectFormFields(t *testing.T) {
	m := loadedModel(t)
	press(m, '/')
	m.filterFields[0].input.SetValue("queue=a OR queue=b")
	m.filterFields[1].input.SetValue("node")
	f, err := compileHostFilter(m.formQuery())
	if err != nil || matchesHost(host{name: "other", queues: []string{"a"}}, f) || !matchesHost(host{name: "node", queues: []string{"b"}}, f) {
		t.Fatalf("%s: %v", m.formQuery(), err)
	}
}
