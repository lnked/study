package course

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

type ExperimentText struct {
	Why        string `json:"why"`
	How        string `json:"how"`
	Experiment string `json:"experiment"`
}

type Experiment struct {
	Answer  int                       `json:"answer"`
	Example string                    `json:"example"`
	Outputs []string                  `json:"outputs"`
	Correct int                       `json:"correct"`
	Text    map[string]ExperimentText `json:"text"`
}

//go:embed experiments.json
var experimentData []byte

var experiments = func() map[string]Experiment {
	var all map[string]Experiment
	if err := json.Unmarshal(experimentData, &all); err != nil {
		panic(err)
	}
	return all
}()

func (e Experiment) validate(choices []string) error {
	if e.Answer < 0 || e.Answer >= len(choices) || len(e.Outputs) != 2 || e.Correct < 0 || e.Correct >= 2 || e.Outputs[0] == e.Outputs[1] || !nonempty(e.Outputs) || !nonempty([]string{e.Example}) {
		return fmt.Errorf("invalid prediction")
	}
	for _, locale := range []string{"ru", "en", "es", "pt-BR", "de", "fr", "zh-CN"} {
		t := e.Text[locale]
		if !nonempty([]string{t.Why, t.How, t.Experiment}) {
			return fmt.Errorf("missing experiment in %s", locale)
		}
	}
	return nil
}
