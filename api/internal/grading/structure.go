package grading

import "go/ast"

// These requirements only apply where the exercise explicitly asks for a
// construct. This is a syntactic check, not a proof of data flow.
func structureHint(stage, id string, body *ast.BlockStmt) string {
	var loop, branch, ranged bool
	var launches int
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			// Some workshop templates return an immediately invoked closure.
			if f, ok := n.Fun.(*ast.FuncLit); ok {
				ast.Inspect(f.Body, visit)
			}
		case *ast.GoStmt:
			launches++
		case *ast.ForStmt:
			loop = true
		case *ast.RangeStmt:
			ranged = true
		case *ast.IfStmt, *ast.SwitchStmt:
			branch = true
		}
		return true
	}
	ast.Inspect(body, visit)
	if stage == "conditions" && !branch {
		return "Внутри Solve выберите ветку с помощью if или switch."
	}
	switch stage + "/" + id {
	case "channels/final", "slices/sum", "maps/new-key":
		if !ranged {
			return "Внутри Solve переберите значения циклом for с range."
		}
	case "goroutines/final", "goroutines/double", "goroutines/second", "goroutines/pipeline":
		if launches < 2 {
			return "Сохраните запуск первой горутины и добавьте в Solve ещё один вызов с go."
		}
	case "arrays/total", "interfaces/list":
		if !loop && !ranged {
			return "Внутри Solve сложите значения в цикле for."
		}
	}
	if stage == "loops" && !loop && !ranged {
		return "Внутри Solve используйте цикл for. Подойдёт и for с range."
	}
	return ""
}
