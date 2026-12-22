package course

import (
	"errors"
	"fmt"
	"strings"
)

// Section IDs are local to the guide. Text and translations can change without
// moving existing trace bookmarks or assessment credit.
type Guide struct {
	Experiment   Experiment           `json:"experiment"`
	TraceText    map[string]TraceText `json:"traceText,omitempty"`
	Translations map[string]GuideText `json:"translations,omitempty"`
	ID           string               `json:"id"`
	Sections     []Section            `json:"sections"`
	Example      string               `json:"example"`
	Question     string               `json:"question"`
	Choices      []string             `json:"choices"`
	Explanation  string               `json:"explanation"`
	Summary      string               `json:"summary"`
	Diagram      *Diagram             `json:"diagram,omitempty"`
}

type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type Diagram struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Frames []Frame `json:"frames"`
}
type Frame struct {
	Line    int    `json:"line"`
	Caption string `json:"caption"`
	Rows    []Row  `json:"rows"`
}
type Row struct {
	Label string   `json:"label"`
	Cells []string `json:"cells"`
}

func guide(id, title, concept, practice, action, example, question, a, b, explanation, summary string) Guide {
	return Guide{experiments[id], nil, translationsFor(id), id, []Section{{"concept", title, concept}, {"practice", practice, action}}, example, question, []string{a, b}, explanation, summary, diagrams[id]}
}

func (g Guide) validate() error {
	if err := g.Experiment.validate(g.Choices); err != nil {
		return err
	}
	if !validID.MatchString(g.ID) || len(g.Sections) < 2 || !nonempty([]string{g.Example, g.Question, g.Explanation, g.Summary}) || len(g.Choices) != 2 || !nonempty(g.Choices) || g.Choices[0] == g.Choices[1] {
		return errors.New("incomplete guide")
	}
	seen := map[string]bool{}
	for _, s := range g.Sections {
		if !validID.MatchString(s.ID) || seen[s.ID] || !nonempty([]string{s.Title, s.Text}) {
			return errors.New("invalid guide section")
		}
		seen[s.ID] = true
	}
	d := g.Diagram
	if d == nil {
		return nil
	}
	if !validID.MatchString(d.ID) || strings.TrimSpace(d.Title) == "" || len(d.Frames) < 3 {
		return errors.New("invalid diagram")
	}
	lines := strings.Split(g.Example, "\n")
	for i, f := range d.Frames {
		if f.Line < 1 || f.Line > len(lines) || !nonempty([]string{f.Caption, lines[f.Line-1]}) || len(f.Rows) == 0 || len(f.Rows) != len(d.Frames[0].Rows) {
			return fmt.Errorf("invalid diagram frame %d", i)
		}
		labels := map[string]bool{}
		for j, r := range f.Rows {
			if strings.TrimSpace(r.Label) == "" || labels[r.Label] || !nonempty(r.Cells) || r.Label != d.Frames[0].Rows[j].Label {
				return fmt.Errorf("invalid diagram row %d", j)
			}
			labels[r.Label] = true
		}
	}
	return nil
}

// These compact editions share the original code and the choice order.
// Only the current lesson goes through the authorized lesson endpoint.
type GuideText struct {
	Theory      string    `json:"theory"`
	Practice    string    `json:"practice"`
	Question    string    `json:"question"`
	Choices     [2]string `json:"choices"`
	Explanation string    `json:"explanation"`
	Summary     string    `json:"summary"`
}

var editions = map[string]map[string]GuideText{
	"en": guideen, "es": guidees, "pt-BR": guideptBR, "de": guidede, "fr": guidefr, "zh-CN": guidezhCN,
}

func translationsFor(id string) map[string]GuideText {
	texts := make(map[string]GuideText, len(editions))
	for locale, edition := range editions {
		if text, ok := edition[id]; ok {
			texts[locale] = text
		}
	}
	return texts
}
