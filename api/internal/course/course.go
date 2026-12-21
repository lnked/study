package course

import (
	"fmt"
	"regexp"
	"strings"
)

type Course struct {
	Version string
	Modules []Module
}

type Module struct {
	ID, Title string
	Stages    []Stage
}

type Stage struct {
	ID, Title, Requires string
	Lessons             []Lesson
}

type Lesson struct {
	ID, Title, Text string
	Walkthrough     Walkthrough
	Tasks           []Task
}

type Task struct {
	ID, Title string
	Variants  []Variant
}

type Variant struct {
	ID, Prompt, Answer string
	HiddenTests        []string
}

var validID = regexp.MustCompile("^[a-z][a-z0-9-]*$")

func (c Course) Validate() error {
	if strings.TrimSpace(c.Version) == "" || len(c.Modules) == 0 {
		return fmt.Errorf("missing course version or modules")
	}
	ids := make(idSet)
	dependencies := make(map[string]string)
	for _, m := range c.Modules {
		if err := ids.claim(m.ID, m.Title); err != nil {
			return err
		}
		if len(m.Stages) == 0 {
			return fmt.Errorf("empty module %q", m.ID)
		}
		for _, s := range m.Stages {
			if err := ids.claim(s.ID, s.Title); err != nil {
				return err
			}
			dependencies[s.ID] = s.Requires
			for _, lesson := range s.Lessons {
				if err := ids.checkLesson(lesson); err != nil {
					return err
				}
			}
		}
	}
	for id := range dependencies {
		seen := map[string]bool{}
		for current := id; current != ""; current = dependencies[current] {
			if _, ok := dependencies[current]; !ok {
				return fmt.Errorf("missing prerequisite %q", current)
			}
			if seen[current] {
				return fmt.Errorf("cycle at stage %q", current)
			}
			seen[current] = true
		}
	}
	return nil
}

func nonempty(values []string) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}

type idSet map[string]bool

func (ids idSet) claim(id, title string) error {
	if !validID.MatchString(id) || ids[id] || strings.TrimSpace(title) == "" {
		return fmt.Errorf("invalid or duplicate item %q", id)
	}
	ids[id] = true
	return nil
}

func (ids idSet) checkLesson(lesson Lesson) error {
	if err := ids.claim(lesson.ID, lesson.Title); err != nil {
		return err
	}
	if strings.TrimSpace(lesson.Text) == "" {
		return fmt.Errorf("empty lesson %q", lesson.ID)
	}
	if lesson.Walkthrough.Guide.ID != lesson.ID {
		return fmt.Errorf("guide mismatch for %s", lesson.ID)
	}
	if err := lesson.Walkthrough.Guide.validate(); err != nil {
		return fmt.Errorf("%s: %w", lesson.ID, err)
	}
	if err := lesson.Walkthrough.validate(); err != nil {
		return fmt.Errorf("lesson %q: %w", lesson.ID, err)
	}
	for _, task := range lesson.Tasks {
		if err := ids.claim(task.ID, task.Title); err != nil {
			return err
		}
		if len(task.Variants) == 0 {
			return fmt.Errorf("missing variants for %q", task.ID)
		}
		for _, v := range task.Variants {
			if err := ids.claim(v.ID, v.Prompt); err != nil {
				return err
			}
			if strings.TrimSpace(v.Answer) == "" || !nonempty(v.HiddenTests) {
				return fmt.Errorf("incomplete variant %q", v.ID)
			}
		}
	}
	return nil
}
