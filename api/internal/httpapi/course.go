package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/lnked/study/api/internal/course"
)

type outline struct {
	Version string   `json:"version"`
	Modules []module `json:"modules"`
}
type module struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Stages []stage `json:"stages"`
}
type stage struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func New(c course.Course, login Login) http.Handler {
	public := outline{Version: c.Version}
	for _, m := range c.Modules {
		item := module{ID: m.ID, Title: m.Title}
		for _, s := range m.Stages {
			item.Stages = append(item.Stages, stage{ID: s.ID, Title: s.Title})
		}
		public.Modules = append(public.Modules, item)
	}
	mux := http.NewServeMux()
	login.register(mux)
	login.registerProgress(mux)
	mux.HandleFunc("GET /api/v1/course", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(public)
	})
	return mux
}
