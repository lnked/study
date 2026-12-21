package course

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestLessonGuides(t *testing.T) {
	catalog := Catalog()
	if err := catalog.Validate(); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	scenes := map[string]bool{}
	conf := types.Config{Importer: importer.Default()}
	for _, m := range catalog.Modules {
		for _, s := range m.Stages {
			for _, l := range s.Lessons {
				g := l.Walkthrough.Guide
				seen[g.ID] = true
				if d := g.Diagram; d != nil {
					if scenes[d.ID] {
						t.Fatalf("duplicate diagram %s", d.ID)
					}
					scenes[d.ID] = true
				}
				// Type-check the fragment inside the same package as the lesson. This
				// resolves imports and lesson-specific declarations without running Go.
				src := strings.Replace(l.Walkthrough.Code, "func main()", "func original()", 1) + "\nfunc main(){\n" + g.Example + "\n}"
				files := token.NewFileSet()
				f, err := parser.ParseFile(files, "main.go", src, 0)
				if err != nil {
					t.Errorf("%s: %v", g.ID, err)
					continue
				}
				if _, err := conf.Check("main", files, []*ast.File{f}, nil); err != nil {
					t.Errorf("%s: %v", g.ID, err)
				}
			}
		}
	}
	if len(seen) != 36 || len(seen) != len(guides) || len(scenes) != 13 || len(scenes) != len(diagrams) {
		t.Fatalf("unmatched guides %d or diagrams %d", len(seen), len(scenes))
	}
}

func TestGuideValidation(t *testing.T) {
	for name, change := range map[string]func(*Guide){
		"duplicate section": func(g *Guide) { g.Sections[1].ID = g.Sections[0].ID },
		"missing summary":   func(g *Guide) { g.Summary = " " },
		"duplicate option":  func(g *Guide) { g.Choices[0] = g.Choices[1] },
		"missing caption":   func(g *Guide) { g.Diagram.Frames[0].Caption = "" },
		"wrong line":        func(g *Guide) { g.Diagram.Frames[0].Line = 88 },
		"lost state":        func(g *Guide) { g.Diagram.Frames[1].Rows = nil },
		"empty cells":       func(g *Guide) { g.Diagram.Frames[1].Rows[0].Cells = nil },
	} {
		t.Run(name, func(t *testing.T) {
			g := guide("declare", "one", "a", "two", "b", "a\nb\nc\nd", "q", "a", "b", "feedback", "summary")
			d := *g.Diagram
			d.Frames = append([]Frame(nil), d.Frames...)
			for i := range d.Frames {
				d.Frames[i].Rows = append([]Row(nil), d.Frames[i].Rows...)
			}
			g.Diagram = &d
			if err := g.validate(); err != nil {
				t.Fatal(err)
			}
			change(&g)
			if g.validate() == nil {
				t.Fatal("accepted invalid guide")
			}
		})
	}
}
