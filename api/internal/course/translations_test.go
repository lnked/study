package course

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Recheck translations against changes to the teaching material before
// updating these source fingerprints. No localized copy runs as Go code.
func TestTranslationSources(t *testing.T) {
	for path, want := range map[string]string{
		"guide_data.go":    "38959784d9d994e98a66e8ec53ea543709532e76ae93b056aabfa28a05461175",
		"examples.go":      "a5b28e96735687a00f09467effdf843f73b70448e2e38d1e2da42bb57f75ad25",
		"functions.go":     "cce099f1785039fa309fe9403b15ce060ace3e42d330a7560b53230a1e84cc4c",
		"workshop_data.go": "22489caba993170f702a9ed1bafe9f5d8c485db1d4cf081431079302a02fd86c",
		"workshops.go":     "bc744c973c87906b542a90628f371a606b1cb8afa49fc3fcd933d483744632b0",
		"reading_notes.go": "18016184d507b4bc169e5224aa8f8a95aad8e493b1c735385f3adb11635cd009",
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
			t.Errorf("%s changed, review all six editions before accepting %s", path, got)
		}
	}
}

func TestLessonTranslations(t *testing.T) {
	locales := []string{"en", "es", "pt-BR", "de", "fr", "zh-CN"}
	for _, locale := range locales {
		if len(editions[locale]) != len(guides) {
			t.Fatalf("incomplete guide set %s", locale)
		}
	}
	count := 0
	for _, m := range Catalog().Modules {
		for _, stage := range m.Stages {
			for _, l := range stage.Lessons {
				count++
				g := l.Walkthrough.Guide
				for _, locale := range locales {
					text := g.Translations[locale]
					trace := g.TraceText[locale]
					if strings.TrimSpace(trace.Mistake) == "" || len(trace.Steps) != len(l.Walkthrough.Steps) || !nonempty(trace.Steps) {
						t.Errorf("missing trace %s/%s", l.ID, locale)
					}
					if !nonempty([]string{text.Theory, text.Practice, text.Question, text.Choices[0], text.Choices[1], text.Explanation, text.Summary}) || text.Choices[0] == text.Choices[1] || text.Theory == g.Sections[0].Text || text.Summary == g.Summary {
						t.Errorf("%s: incomplete edition %s", l.ID, locale)
					}
					for i, h := range l.Walkthrough.Hints {
						if translated := LessonHint(l.ID, i+1, locale, h); translated == h || strings.TrimSpace(translated) == "" || translated == l.Walkthrough.Code {
							t.Errorf("missing hint %s/%s/%d", l.ID, locale, i+1)
						}
					}
					if LessonHint(l.ID, 4, locale, l.Walkthrough.Code) != l.Walkthrough.Code || LessonHint(l.ID, 1, locale, "") != "" {
						t.Error("changed solution or populated empty hint")
					}
				}
				for _, locale := range []string{"ru", "invalid", ""} {
					if LessonHint(l.ID, 1, locale, "source") != "source" {
						t.Fatal("unexpected fallback")
					}
				}
			}
		}
	}
	if count != 36 {
		t.Fatal("lesson translation coverage changed")
	}
}
