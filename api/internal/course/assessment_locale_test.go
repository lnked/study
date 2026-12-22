package course

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestAssessmentLocales(t *testing.T) {
	slots := regexp.MustCompile(`\{([0-9]+|n|yes|no|bonus)\}`)
	for _, m := range Catalog().Modules {
		for _, stage := range m.Stages {
			for _, v := range []int{1, 2, 3, 13, 49, 50, 1234} {
				for _, c := range Challenges(stage.ID, v) {
					for locale := range hintLocales {
						check := func(source, text string) {
							t.Helper()
							if text == "" || text == source || slots.MatchString(text) {
								t.Fatalf("%s/%s/%d %s: %q => %q", stage.ID, c.ID, v, locale, source, text)
							}
						}
						if requirement := SkillRequirement(stage.ID, c.ID); requirement != "" {
							check(requirement, AssessmentText(locale, requirement))
						}
						for _, s := range []string{c.Kind, c.Title, c.Feedback} {
							check(s, AssessmentText(locale, s))
						}
						for _, s := range c.Hints {
							check(s, AssessmentHint(locale, s))
						}
						p := AssessmentPrompt(locale, c.Prompt)
						check(c.Prompt, p)
						if len(c.Cases) > 0 && !strings.Contains(p, fmt.Sprintf("n = %d", c.Cases[0].Input)) {
							t.Fatalf("missing example in %q", p)
						}
						if branch := branchSuffix.FindStringSubmatch(c.Prompt); branch != nil && (!strings.Contains(p, branch[2]) || !strings.Contains(p, branch[3])) {
							t.Fatalf("missing answer literals in %q", p)
						}
						if b := bonusSuffix.FindStringSubmatch(c.Prompt); b != nil && !strings.Contains(p, b[1]) {
							t.Fatalf("missing bonus in %q", p)
						}
					}
				}
			}
		}
	}
	for _, locale := range []string{"ru", "invalid", ""} {
		c := Challenges("conditions", 2)[9]
		if AssessmentPrompt(locale, c.Prompt) != c.Prompt || AssessmentText(locale, c.Title) != c.Title || AssessmentHint(locale, c.Hints[0]) != c.Hints[0] {
			t.Fatalf("unsafe fallback for %s", locale)
		}
	}
}
