package progress

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lnked/study/api/internal/runner"
)

func TestCalculatorGrade(t *testing.T) {
	const all = "5.5\n-7\n-12\n4.5\nERROR\nERROR\nERROR\nERROR\n"
	for _, tc := range []struct {
		status, output string
		pass           bool
	}{
		{"ok", all, true}, {"ok", all + "extra\n", false}, {"runtime_error", all, false},
		{"ok", strings.Replace(all, "-7", "7", 1), false}, {"ok", "", false},
	} {
		if ProjectPassed(grade(runner.Result{Status: tc.status, Output: tc.output})) != tc.pass {
			t.Fatalf("wrong grade: %v", tc)
		}
	}
}

func TestCalculatorDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires local sandbox")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	docker, err := runner.NewDocker(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer docker.Close()
	run := func(files runner.Files) runner.Result {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
		defer cancel()
		got, err := docker.Run(ctx, runner.Job{Calculator: &files, Input: CalculatorInput()})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	initial, err := (Project{Source: starter}).Files()
	if err != nil {
		t.Fatal(err)
	}
	if got := run(initial); got.Status != "ok" || ProjectPassed(grade(got)) {
		t.Fatalf("unexpected starter result: %v", got)
	}
	files := runner.Files{
		Calc: `package calc
import "errors"
func Calculate(a,b float64,op string)(float64,error){
 switch op {
 case "+":return a+b,nil
 case "-":return a-b,nil
 case "*":return a*b,nil
 case "/":if b!=0{return a/b,nil}
 }
 return 0,errors.New("operation")
}`,
		Parse: `package calc
import ("errors";"strconv";"strings")
func Parse(line string)(float64,string,float64,error){
 fields:=strings.Fields(line)
 if len(fields)!=3{return 0,"",0,errors.New("input")}
 a,err:=strconv.ParseFloat(fields[0],64)
 if err!=nil{return 0,"",0,err}
 b,err:=strconv.ParseFloat(fields[2],64)
 return a,fields[1],b,err
}`,
	}
	if got := run(files); !ProjectPassed(grade(got)) {
		t.Fatalf("solution failed: %v", got)
	}
	files.Calc = "package calc\nfunc Broken("
	if got := run(files); got.Status != "compile_error" || !strings.Contains(got.Output, "calc/calc.go:2") {
		t.Fatalf("missing file diagnostic: %v", got)
	}
}

func TestCalculatorSourceSize(t *testing.T) {
	for _, size := range []int{runner.MaxSource, runner.MaxSource + 1} {
		const empty = `{"calc":"","parse":""}`
		p := Project{Source: strings.Replace(empty, `""`, `"`+strings.Repeat("x", size-len(empty))+`"`, 1)}
		_, err := p.Files()
		if (err == nil) != (size == runner.MaxSource) {
			t.Fatalf("invalid size result for %d", size)
		}
	}
}
