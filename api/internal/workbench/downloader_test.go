package workbench

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lnked/study/api/internal/runner"
)

func TestDownloaderCheckDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("requires Docker")
	}
	d, err := runner.NewDocker(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	p, _ := Find("downloader")
	files := reference["downloader"]
	for _, tc := range []struct {
		name, logic string
		want        bool
	}{
		{"three", files[1], true},
		{"two", strings.Replace(files[1], "range 3", "range 2", 1), true},
		{"sequential", strings.Replace(files[1], "range 3", "range 1", 1), false},
		{"unbounded", strings.Replace(files[1], "range 3", "range len(a)", 1), false},
		{"unfinished", strings.Replace(files[1], "wg.Wait();", "wg.Wait();go func(){select{}}();", 1), false},
		{"bypass", `package main
 import "strings"
 func Handle(s string) string {a:=strings.Fields(s);for i,v:=range a{if v=="missing"{return "ERROR"};a[i]="data:"+v};return strings.Join(a,",")}`, false},
		{"unordered", `package main
 import "strings"
 func Handle(s string)string{a:=strings.Fields(s); c:=make(chan string,len(a)); jobs:=make(chan string,len(a));for _,v:=range a{jobs<-v};close(jobs)
 for range 2{go func(){for v:=range jobs{x,_:=Fetch(v);c<-x}}()}
 for i:=range a {a[i]=<-c};for _,x:=range a{if x==""{return "ERROR"}};return strings.Join(a,",")}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := p.CheckJob("downloader", strings.Replace(files[0], "func Fetch", "func /* model */ Fetch", 1), tc.logic)
			got, err := d.Run(t.Context(), job)
			if err != nil || got.Status == "compile_error" || (got.Status == "ok" && !slices.Contains(p.Results(got.Output), false)) != tc.want {
				t.Fatalf("%v %s %q", err, got.Status, got.Output)
			}
		})
	}
}
