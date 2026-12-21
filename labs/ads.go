package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"strconv"
	"strings"

	"unicode/utf8"
)

type Ad struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
}

type repository interface {
	Insert(context.Context, Ad) (Ad, error)
	List(context.Context) ([]Ad, error)
	Read(context.Context, int) (Ad, error)
	Delete(context.Context, int) error
}

var errMissing = errors.New("ad not found")

type api struct{ db repository }

func NewAPI(token string) (http.Handler, error) {
	return newAPI(token, newMemory())
}

func newAPI(token string, db repository) (http.Handler, error) {
	if strings.TrimSpace(token) == "" || strings.ContainsAny(token, " \r\n\t") {
		return nil, errors.New("set LAB_TOKEN to a nonempty token without whitespace")
	}
	s := &api{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ads", s.list)
	mux.HandleFunc("GET /ads/{id}", s.read)
	mux.HandleFunc("POST /ads", authorize(token, s.create))
	mux.HandleFunc("DELETE /ads/{id}", authorize(token, s.remove))
	return mux, nil
}

func authorize(token string, next http.HandlerFunc) http.HandlerFunc {
	expected := []byte("Bearer " + token)
	return func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Values("Authorization")) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), expected) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (s *api) create(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}
	var in struct {
		Title string `json:"title"`
		Price *int   `json:"price"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&in) != nil || decoder.Decode(new(any)) != io.EOF {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || strings.ContainsRune(title, 0) || utf8.RuneCountInString(title) > 120 || in.Price == nil || *in.Price < 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	ad, err := s.db.Insert(r.Context(), Ad{Title: title, Price: *in.Price})
	if err != nil {
		storageError(w, err)
		return
	}
	w.Header().Set("Location", "/ads/"+strconv.Itoa(ad.ID))
	reply(w, http.StatusCreated, ad)
}

func storageError(w http.ResponseWriter, err error) {
	if errors.Is(err, errMissing) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	// Never expose connection strings, SQL statements or driver errors.
	w.WriteHeader(http.StatusServiceUnavailable)
}

func (s *api) list(w http.ResponseWriter, r *http.Request) {
	ads, err := s.db.List(r.Context())
	if err != nil {
		storageError(w, err)
		return
	}
	reply(w, http.StatusOK, ads)
}

func (s *api) read(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		storageError(w, errMissing)
		return
	}
	ad, err := s.db.Read(r.Context(), id)
	if err != nil {
		storageError(w, err)
		return
	}
	reply(w, http.StatusOK, ad)
}

func (s *api) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		storageError(w, errMissing)
		return
	}
	if err := s.db.Delete(r.Context(), id); err != nil {
		storageError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
