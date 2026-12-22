package workbench

import (
	"github.com/lnked/study/api/internal/runner"
	"go/ast"
	"go/parser"
	"go/token"
)

// CheckJob keeps the editable files intact for saving and ordinary runs.
// Only the check wraps the model's real Fetch with a scheduling barrier.
func (p Project) CheckJob(id, model, logic string) runner.Job {
	job := runner.Job{Source: p.Main, Model: model, Logic: logic, Input: p.input}
	if id != "downloader" {
		return job
	}
	job.Source = downloadCheck
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "model.go", model, parser.SkipObjectResolution)
	if err != nil {
		return job
	}
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok || f.Recv != nil || f.Name.Name != "Fetch" {
			continue
		}
		offset := set.File(f.Name.Pos()).Offset(f.Name.Pos())
		job.Model = model[:offset] + "studyFetch" + model[offset+len("Fetch"):]
		break
	}
	return job
}

// Use the sandbox's execution timeout as a single deadline. There is no
// timing threshold for concurrency. Hold the first request until another
// finishes and let runnable workers reach the barrier before releasing any.
const downloadCheck = `package main
import ("bufio";"fmt";"os";"runtime";"sync";"strings")

var downloads struct{
 sync.Mutex
 gate chan struct{}
 active, calls int
 failed bool
 names map[string]int
}

func Fetch(name string)(string,error){
 d:=&downloads
 d.Lock()
 d.active++
 d.calls++
 d.names[name]++
 if d.active>3{d.failed=true}
 first:=d.gate!=nil&&d.calls==1
 gate:=d.gate
 d.Unlock()
 if first{<-gate}
 // Give all other runnable workers a chance to enter Fetch.
 runtime.Gosched()
 value,err:=studyFetch(name)
 d.Lock()
 d.active--
 if gate!=nil&&!first&&d.gate!=nil{
  close(gate)
  d.gate=nil
 }
 d.Unlock()
 return value,err
}

func main(){
 scan:=bufio.NewScanner(os.Stdin)
 baseline:=runtime.NumGoroutine()
 for scan.Scan(){
  line:=scan.Text()
  names:=strings.Fields(line)
  d:=&downloads
  d.Lock()
  d.names=make(map[string]int)
  d.calls=0
  if len(names)==5{d.gate=make(chan struct{})}
  d.Unlock()
  result:=Handle(line)
  runtime.Gosched()
  d.Lock()
  if d.failed||d.active!=0||d.gate!=nil||runtime.NumGoroutine()!=baseline{return}
  if result!="ERROR"{
   for _,name:=range names{d.names[name]--}
   for _,count:=range d.names{if count!=0{return}}
  }
  d.Unlock()
  fmt.Println(result)
 }
}
`
