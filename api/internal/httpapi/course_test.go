package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/lnked/study/api/internal/course"
)

func TestPublicOutline(t *testing.T) {
	c := course.Catalog()
	c.Modules = c.Modules[:1]
	c.Modules[0].Stages = c.Modules[0].Stages[:2]
	w := httptest.NewRecorder()
	New(c, Login{}).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/course", nil))
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("unexpected response: %v", w)
	}
	const expected = `{"version":"1.9.0","modules":[{"id":"basics","title":"Основы","stages":[{"id":"intro","title":"Знакомство с Go"},{"id":"types","title":"Переменные и типы данных"}]}]}`
	var got, want any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected public fields or values: %s", w.Body)
	}
}

func TestUnsupportedRequests(t *testing.T) {
	handler := New(course.Catalog(), Login{})
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"POST", "/api/v1/course", 405},
		{"GET", "/api/v2/course", 404},
		{"GET", "/api/v1/course/answers", 404},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d", tc.method, tc.path, w.Code)
		}
	}
}
