package course

import "testing"

func TestCatalog(t *testing.T) {
	c := Catalog()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(c.Modules) != 7 {
		t.Fatal("expected seven modules")
	}
	previous := ""
	total := 0
	for _, m := range c.Modules {
		for _, stage := range m.Stages {
			if stage.Requires != previous {
				t.Fatalf("%s should follow %s", stage.ID, previous)
			}
			previous = stage.ID
			total++
		}
	}
	if total != 35 {
		t.Fatalf("got %d stages", total)
	}
}

func TestLessonIdentityAcrossRevisions(t *testing.T) {
	stages := Catalog().Modules[0].Stages
	completed := map[string]bool{stages[0].Lessons[0].ID: true}
	revised := Catalog()
	revised.Version = "1.3.1"
	updated := revised.Modules[0].Stages
	updated[0].Lessons[0].Text = "Новый текст."
	updated[1].Title = "Новое название"
	if err := revised.Validate(); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"print-line", "declare"} {
		lesson := updated[i].Lessons[0]
		if lesson.ID != id || completed[lesson.ID] != (i == 0) {
			t.Fatalf("unexpected lesson or progress: %s", lesson.ID)
		}
	}
}

func TestInvalidCatalog(t *testing.T) {
	for name, change := range map[string]func([]Stage){
		"duplicate":         func(s []Stage) { s[1].ID = s[0].ID },
		"bad ID":            func(s []Stage) { s[0].ID = " " },
		"missing stage":     func(s []Stage) { s[0].Requires = "unknown" },
		"wrong kind":        func(s []Stage) { s[1].Requires = s[0].Lessons[0].ID },
		"cycle":             func(s []Stage) { s[0].Requires = s[1].ID },
		"empty walkthrough": func(s []Stage) { s[0].Lessons[0].Walkthrough.Steps = nil },
	} {
		t.Run(name, func(t *testing.T) {
			c := Catalog()
			change(c.Modules[0].Stages)
			if err := c.Validate(); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}
}

func TestReadingNotes(t *testing.T) {
	seen := map[string]bool{}
	for _, module := range Catalog().Modules {
		for _, stage := range module.Stages {
			for _, lesson := range stage.Lessons {
				seen[lesson.ID] = true
				for _, lang := range []string{"en", "es", "pt-BR", "de", "fr", "zh-CN"} {
					if len(lesson.Walkthrough.ReadingNotes[lang]) < 16 {
						t.Errorf("%s missing %s", lesson.ID, lang)
					}
				}
			}
		}
	}
	if len(seen) != 36 || len(seen) != len(readingNotes) {
		t.Fatal("unmatched reading notes")
	}
}

func TestChallengeValidation(t *testing.T) {
	for name, change := range map[string]func([]Challenge){
		"duplicate":         func(q []Challenge) { q[1].ID = q[0].ID },
		"missing solution":  func(q []Challenge) { q[0].Solution = " " },
		"missing hint":      func(q []Challenge) { q[0].Hints[2] = "" },
		"missing control":   func(q []Challenge) { q[len(q)-1].Control = false },
		"multiple controls": func(q []Challenge) { q[0].Control = true },
	} {
		t.Run(name, func(t *testing.T) {
			q := Challenges("intro", 1)
			change(q)
			if validateChallenges(q) == nil {
				t.Fatal("accepted invalid challenge set")
			}
		})
	}
}
