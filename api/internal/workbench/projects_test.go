package workbench

import (
	"encoding/json"
	"github.com/lnked/study/api/internal/runner"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestContracts(t *testing.T) {
	for id := range projects {
		p, _ := Find(id)
		data, _ := json.Marshal(p)
		if strings.Contains(string(data), `"input":`) || strings.Contains(string(data), `"expected":`) {
			t.Fatalf("private input %s", id)
		}
		if slices.Contains(p.Results(p.expected), false) || !slices.Contains(p.Results(p.expected+"x"), false) || !slices.Contains(p.Results(""), false) {
			t.Fatal(id)
		}
	}
}

func TestProjectsDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires Docker")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for id, src := range reference {
		t.Run(id, func(t *testing.T) {
			p, _ := Find(id)
			for _, tc := range []struct{ input, output string }{{p.Example, p.Output}, {p.input, p.expected}} {
				got, err := d.Run(t.Context(), runner.Job{Source: p.Main, Model: src[0], Logic: src[1], Input: tc.input})
				if err != nil || got.Status != "ok" || got.Output != tc.output {
					t.Fatalf("%v %s %q", err, got.Status, got.Output)
				}
			}
		})
	}
}

var reference = map[string][2]string{
	"contacts": {`package main
var book=map[string]string{}`, `package main
import "strings"
func Handle(s string) string {
 f:=strings.Fields(s); if len(f)<2{return "ERROR"}
 if len(f)==3&&f[0]=="PUT"{book[f[1]]=f[2];return "OK"}
 if len(f)!=2{return "ERROR"}
 v,ok:=book[f[1]]
 switch f[0]{case "GET":if ok{return v};case "DEL":if ok{delete(book,f[1]);return "OK"};default:return "ERROR"}
 return "NONE"
}`},
	"expenses": {`package main
type Expense struct{Group string;Amount int}`, `package main
import "encoding/json"
func Handle(s string)string{
 var rows []Expense
 if json.Unmarshal([]byte(s),&rows)!=nil||rows==nil{return "ERROR"}
 m:=map[string]int{}
 for _,r:=range rows {if r.Amount<0||r.Group==""{return "ERROR"};m[r.Group]+=r.Amount}
 b,_:=json.Marshal(m);return string(b)
}`},
	"downloader": {`package main
import "errors"
func Fetch(s string)(string,error){if s=="missing"{return "",errors.New("missing")};return "data:"+s,nil}`, `package main
import("strings";"sync")
func Handle(s string)string{
 a:=strings.Fields(s);ch:=make(chan int,len(a))
 for i:=range a {ch<-i};close(ch)
 var wg sync.WaitGroup
 for range 3 {wg.Go(func(){for i:=range ch {a[i],_=Fetch(a[i])}})}
 wg.Wait();for _,x:=range a {if x==""{return "ERROR"}}
 return strings.Join(a,",")
}`},
	"rest":    {model, strings.Replace(strings.Replace(solution, `r.Header.Get("Authorization")!="demo"`, "false", 1), `r.Method=="DELETE"`, "false", 1)},
	"backend": {model, solution},
}

const model = `package main
var ads=[]string{}`
const solution = `package main
import("encoding/json";"net/http";"io";"strings";"fmt")
func Handle(w http.ResponseWriter,r *http.Request){
 if r.Method=="GET"{json.NewEncoder(w).Encode(ads);return}
 if r.Header.Get("Authorization")!="demo"{http.Error(w,"ERROR",401);return}
 if r.Method=="POST"{
 b,_:=io.ReadAll(r.Body);s:=strings.TrimSpace(string(b));if s==""{http.Error(w,"ERROR",400);return}
 ads=append(ads,s);w.WriteHeader(201)
 }else if r.Method=="DELETE"{
 if len(ads)==0{http.Error(w,"ERROR",404);return};ads=ads[:len(ads)-1]
 }else{http.Error(w,"ERROR",405);return}
 fmt.Fprintln(w,"OK")
}`
