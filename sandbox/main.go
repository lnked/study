// The supervisor runs as PID 1 inside the disposable sandbox. Exiting it
// terminates all descendants, including children that inherited stdout.
package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	compileError = 20
	runtimeError = 21
	timeout      = 22
	unavailable  = 23
)

func main() {
	time.AfterFunc(14*time.Second, func() { os.Exit(timeout) })
	// Only the supervisor chooses paths; no client-supplied names or commands.
	var job struct {
		Source, Mod, Input, Model, Logic string
		Calculator                       *struct{ Calc, Parse string }
	}
	const maxJob = 256 << 10
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, maxJob+1))
	if err != nil || len(raw) > maxJob || json.Unmarshal(raw, &job) != nil || len(job.Source)+len(job.Logic)+len(job.Model) > 32768 || len(job.Input) > 4096 {
		os.Exit(unavailable)
	}
	if os.Mkdir("/work/tmp", 0700) != nil {
		os.Exit(unavailable)
	}
	write("main.go", job.Source)
	module := "off"
	if files := job.Calculator; files != nil {
		if len(files.Calc)+len(files.Parse) > 32768 || len(job.Mod) > 128 || os.Mkdir("calc", 0700) != nil {
			os.Exit(unavailable)
		}
		write("calc/calc.go", files.Calc)
		write("calc/parse.go", files.Parse)
		write("go.mod", job.Mod)
		module = "on"
	}
	build := exec.Command("/usr/local/go/bin/go", "build", "-p", "1", "-buildvcs=false", "-o", "/work/program", "main.go")
	if job.Model != "" {
		write("model.go", job.Model)
		build.Args = append(build.Args, "model.go")
	}
	if job.Logic != "" {
		write("logic.go", job.Logic)
		build.Args = append(build.Args, "logic.go")
	}
	build.Env = []string{"PATH=/usr/local/go/bin", "HOME=/work", "TMPDIR=/work/tmp", "CGO_ENABLED=0", "GOMAXPROCS=1", "GOCACHE=/cache", "GOTOOLCHAIN=local", "GOENV=off", "GOPROXY=off", "GOSUMDB=off", "GO111MODULE=" + module}
	run(build, 10*time.Second, compileError)
	// go build also accepts library packages, producing a non-executable archive.
	info, err := os.Stat("/work/program")
	if err != nil {
		os.Exit(unavailable)
	}
	if info.Mode().Perm()&0111 == 0 {
		io.WriteString(os.Stderr, "expected package main\n")
		os.Exit(compileError)
	}
	program := exec.Command("/work/program")
	program.Stdin = strings.NewReader(job.Input)
	program.Env = []string{"HOME=/work", "TMPDIR=/work/tmp", "GOMAXPROCS=1"}
	run(program, 2*time.Second, runtimeError)
}

func run(cmd *exec.Cmd, limit time.Duration, failure int) {
	timer := time.AfterFunc(limit, func() { os.Exit(timeout) })
	defer timer.Stop()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			os.Exit(failure)
		}
		os.Exit(unavailable)
	}
}

func write(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		os.Exit(unavailable)
	}
}
