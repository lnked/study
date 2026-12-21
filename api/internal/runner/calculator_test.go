package runner

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculatorProtocol(t *testing.T) {
	for _, bad := range []string{
		`{"calculator":{}}`,
		`{"calculator":{"calc":"a","parse":null}}`,
		`{"calculator":{"calc":"a","calc":"b","parse":""}}`,
		`{"calculator":{"calc":"a","parse":"b","../file":"bad"}}`,
		`{"calculator":{"calc":"a","parse":"b"},"source":"override"}`,
		`{"calculator":{"calc":"a","parse":"b"},"mod":"module forged"}`,
		`{"calculator":{"calc":"a","parse":"b"},"logic":"override"}`,
		`{"calculator":{"calc":"a","parse":"b"},"input":"` + strings.Repeat("x", MaxInput+1) + `"}`,
		`{"calculator":{"calc":"a","parse":"` + strings.Repeat("x", MaxSource) + `"}}`,
	} {
		w := httptest.NewRecorder()
		Handler(func(context.Context, Job) (Result, error) {
			t.Fatal("invalid job reached docker")
			return Result{}, nil
		}).ServeHTTP(w, request(t.Context(), bad))
		if w.Code != 400 {
			t.Fatalf("invalid job: got %d", w.Code)
		}
	}
	payload, err := (Job{Calculator: &Files{Calc: "a", Parse: "b"}, Input: "2 + 3"}).payload()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Source, Mod, Input string
		Calculator         Files
	}
	if err := json.Unmarshal(payload, &got); err != nil || got.Source != CalculatorMain || got.Mod != CalculatorMod || got.Input != "2 + 3" || got.Calculator.Calc != "a" || got.Calculator.Parse != "b" {
		t.Fatal("unexpected project payload")
	}
}
