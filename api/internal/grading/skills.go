package grading

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"

	"github.com/lnked/study/api/internal/course"
)

const setupHint = "Сохраните подготовку данных в начале `Solve` как в шаблоне."
const skillHint = "Используйте подготовленные данные и операции из условия задачи. Одной формулы от `n` недостаточно."

// Compare the statements as parsed, independently of comments and whitespace.
// Only the learner's part may supply evidence for an operation.
func solutionBody(stage, id string, variant int, file *ast.File, solve *ast.FuncDecl) (*ast.BlockStmt, string) {
	setup := course.WorkshopSetup(stage)
	if setup == "" {
		return solve.Body, ""
	}
	template, err := parser.ParseFile(token.NewFileSet(), "", "package main\nfunc Solve(n int) int {\n"+setup+"\n}", parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	prefix := template.Decls[0].(*ast.FuncDecl).Body.List
	if len(solve.Body.List) <= len(prefix) || len(solve.Type.Params.List[0].Names) != 1 || solve.Type.Params.List[0].Names[0].Name != "n" {
		return nil, setupHint
	}
	var got, want bytes.Buffer
	for i, s := range prefix {
		if format.Node(&want, token.NewFileSet(), s) != nil || format.Node(&got, token.NewFileSet(), solve.Body.List[i]) != nil || !bytes.Equal(got.Bytes(), want.Bytes()) {
			return nil, setupHint
		}
	}
	body := &ast.BlockStmt{List: solve.Body.List[len(prefix):]}
	names := map[string]bool{}
	for _, stmt := range prefix {
		switch x := stmt.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				for _, e := range x.Lhs {
					if name, ok := e.(*ast.Ident); ok {
						names[name.Name] = true
					}
				}
			}
		case *ast.DeclStmt:
			for _, spec := range x.Decl.(*ast.GenDecl).Specs {
				if vs, ok := spec.(*ast.ValueSpec); ok {
					for _, name := range vs.Names {
						names[name.Name] = true
					}
				}
			}
		}
	}
	usesData := false
	ast.Inspect(body, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && isBlank(x.Lhs[0]) {
				return false
			}
		case *ast.Ident:
			if names[x.Name] {
				usesData = true
			}
		}
		return true
	})
	if !usesData {
		return nil, skillHint
	}
	if hint := operationHint(stage, id, variant, body, file); hint != "" {
		return nil, hint
	}
	return body, ""
}

func isBlank(expr ast.Expr) bool { id, ok := expr.(*ast.Ident); return ok && id.Name == "_" }

// Follow named helpers too. This checks requested syntax, while the probe
// checks that the result actually responds to different prepared data.
func operationHint(stage, id string, variant int, body *ast.BlockStmt, file *ast.File) string {
	helpers := map[string]*ast.BlockStmt{}
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name != "Solve" && f.Body != nil {
			helpers[f.Name.Name] = f.Body
		}
	}
	calls := map[string]bool{}
	var selection, receive, deref, loop, send, copyStorage bool
	var launches int
	var usesResult bool
	// Visit a helper at most twice. This distinguishes a single launch
	// from two calls to the same launcher and bounds recursive call graphs.
	visits := map[*ast.BlockStmt]int{}
	todo := []*ast.BlockStmt{body}
	enqueue := func(expr ast.Expr, count int) {
		var b *ast.BlockStmt
		switch x := ast.Unparen(expr).(type) {
		case *ast.FuncLit:
			b = x.Body
		case *ast.Ident:
			b = helpers[x.Name]
		}
		for b != nil && visits[b] < 2 && count > 0 {
			visits[b]++
			todo = append(todo, b)
			count--
		}
	}
	bind := func(name ast.Expr, value ast.Expr) {
		id, ok := name.(*ast.Ident)
		f, lit := ast.Unparen(value).(*ast.FuncLit)
		if ok && id.Name != "_" && lit {
			helpers[id.Name] = f.Body
		}
	}
	for len(todo) > 0 {
		b := todo[0]
		todo = todo[1:]
		ast.PreorderStack(b, nil, func(node ast.Node, stack []ast.Node) bool {
			switch x := node.(type) {
			case *ast.FuncLit:
				// The caller schedules reachable literals separately.
				return false
			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i, lhs := range x.Lhs {
						bind(lhs, x.Rhs[i])
					}
				}
				if len(x.Lhs) == 1 && isBlank(x.Lhs[0]) {
					return false
				}
			case *ast.ValueSpec:
				if len(x.Names) == len(x.Values) {
					for i, id := range x.Names {
						bind(id, x.Values[i])
					}
				}
			case *ast.Ident:
				if x.Name == "result" {
					usesResult = true
				}
			case *ast.GoStmt:
				launches += multiplicity(stack)
			case *ast.SendStmt:
				send = true
			case *ast.ArrayType:
				copyStorage = true
			case *ast.CallExpr:
				fun := ast.Unparen(x.Fun)
				if generic, ok := fun.(*ast.IndexExpr); ok {
					fun = generic.X
				}
				name := ""
				switch f := fun.(type) {
				case *ast.Ident:
					name = f.Name
				case *ast.SelectorExpr:
					name = f.Sel.Name
				}
				calls[name] = true
				count := multiplicity(stack)
				enqueue(fun, count)
				if name == "Go" && len(x.Args) == 1 {
					launches += count
					enqueue(x.Args[0], count)
				}
			case *ast.SelectStmt:
				for _, stmt := range x.Body.List {
					clause := stmt.(*ast.CommClause)
					if clause.Comm != nil {
						ast.Inspect(clause.Comm, func(n ast.Node) bool {
							if op, ok := n.(*ast.UnaryExpr); ok && op.Op == token.ARROW {
								selection = true
							}
							return true
						})
					}
				}
			case *ast.StarExpr:
				deref = true
			case *ast.UnaryExpr:
				receive = receive || x.Op == token.ARROW
			case *ast.RangeStmt:
				loop = true
				receive = true
			case *ast.ForStmt:
				loop = true
			}
			return true
		})
	}
	// Two workers may be launched by one statement in a loop.
	twoWorkers := launches >= 2
	switch stage + "/" + id {
	case "goroutines/workers":
		if !twoWorkers || !send || !receive || !usesResult {
			return skillHint
		}
	case "goroutines/final", "goroutines/double", "goroutines/second", "goroutines/pipeline":
		if launches == 0 || !send || !receive || id == "final" && !usesResult {
			return skillHint
		}
	case "sync/mutex":
		if !twoWorkers || !calls["Wait"] || !calls["Lock"] || !calls["Unlock"] {
			return skillHint
		}
	case "sync/repeat":
		if !calls["Go"] || !calls["Wait"] {
			return skillHint
		}
	case "sync/squares", "sql/minimum":
		if !loop {
			return skillHint
		}
	case "slices/clone":
		if !copyStorage && !calls["append"] && !calls["copy"] && !calls["Clone"] {
			return skillHint
		}
	case "slices/truncate":
		if !calls["append"] {
			return skillHint
		}
	}
	if stage == "context" && id == "select" && (!selection || !calls["Done"]) {
		return "Используйте `select` для чтения сигнала `Done`. Проверьте и активный, и отменённый контекст."
	}
	if stage == "channels" && !receive || stage == "generics" && !calls["Sum"] || stage == "interfaces" && !calls["Cost"] || stage == "pointers" && id != "repair" && !deref {
		return skillHint
	}
	if id == "final" {
		for _, name := range requiredFinalCalls(stage, variant) {
			if !calls[name] {
				return skillHint
			}
		}
		if stage == "sync" && variant > 1 {
			// The replacement requires another task in the group. Both
			// WaitGroup.Go and the explicit Add/go/Done idiom are valid.
			if launches == 0 || (!calls["Go"] && !(calls["Add"] && calls["Done"])) {
				return skillHint
			}
		}
		if (stage == "expenses" || stage == "rest" || stage == "backend") && !loop {
			return skillHint
		}
	}
	return ""
}

// A single launch inside a loop can start both workers.
func multiplicity(stack []ast.Node) int {
	for _, parent := range stack {
		switch parent.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return 2
		}
	}
	return 1
}

// Only require APIs named in the assigned control. Replacement controls
// change the goal independently of the example value and parity bonus.
func requiredFinalCalls(stage string, variant int) []string {
	switch stage {
	case "strings":
		if variant == 1 {
			return []string{"ReplaceAll"}
		}
	case "sync":
		if variant > 1 {
			return []string{"Wait"}
		}
	case "methods":
		if variant > 1 {
			return []string{"Add", "Double"}
		}
		return []string{"Add"}
	case "maps", "contacts", "rest":
		return []string{"delete"}
	case "slices", "testing":
		return []string{"append"}
	case "errors":
		return []string{"charge"}
	case "packages":
		return []string{"Atoi"}
	}
	return nil
}
