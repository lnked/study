package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

const MaxInput = 4096
const CalculatorMod = "module study\n\ngo 1.27\n"
const CalculatorMain = `package main

import (
    "bufio"
    "fmt"
    "os"
    "study/calc"
)

func main() {
    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        a, op, b, err := calc.Parse(scanner.Text())
        if err != nil {
            fmt.Println("ERROR")
            continue
        }
        result, err := calc.Calculate(a, b, op)
        if err != nil {
            fmt.Println("ERROR")
            continue
        }
        fmt.Println(result)
    }
}
`

type Files struct {
	Calc  string `json:"calc"`
	Parse string `json:"parse"`
}

// Require both files exactly once, including when a draft contains empty text.
func (f *Files) UnmarshalJSON(data []byte) error {
	invalid := errors.New("expected calc and parse strings")
	dec := json.NewDecoder(bytes.NewReader(data))
	if first, err := dec.Token(); err != nil || first != json.Delim('{') {
		return invalid
	}
	fields := map[string]*string{"calc": &f.Calc, "parse": &f.Parse}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return invalid
		}
		name, ok := key.(string)
		if !ok || fields[name] == nil {
			return invalid
		}
		value, err := dec.Token()
		text, ok := value.(string)
		if err != nil || !ok {
			return invalid
		}
		*fields[name] = text
		delete(fields, name)
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') || len(fields) != 0 || dec.Decode(new(any)) != io.EOF {
		return invalid
	}
	return nil
}

type Job struct {
	Model      string `json:"model,omitempty"`
	Logic      string `json:"logic,omitempty"`
	Source     string `json:"source,omitempty"`
	Calculator *Files `json:"calculator,omitempty"`
	Input      string `json:"input,omitempty"`
}

type ExecuteProject func(context.Context, Files, string) (Result, error)

func (j Job) valid() bool {
	if j.Calculator == nil {
		return len(j.Input) <= MaxInput && len(j.Model)+len(j.Logic)+len(j.Source) <= MaxSource && strings.TrimSpace(j.Source) != ""
	}
	return j.Source == "" && j.Model == "" && j.Logic == "" && len(j.Input) <= MaxInput && len(j.Calculator.Calc)+len(j.Calculator.Parse) <= MaxSource
}

// Generate fixed entry files here, outside the learner-controlled job.
func (j Job) payload() ([]byte, error) {
	if !j.valid() {
		return nil, unavailable
	}
	mod := ""
	if j.Calculator != nil {
		j.Source = CalculatorMain
		mod = CalculatorMod
	}
	return json.Marshal(struct {
		Job
		Mod string
	}{j, mod})
}
