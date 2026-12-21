package main

import (
	"log"
	"net/http"
	"time"

	"github.com/lnked/study/api/internal/course"
	"github.com/lnked/study/api/internal/httpapi"
)

func main() {
	catalog := course.Catalog()
	if err := catalog.Validate(); err != nil {
		log.Fatal(err)
	}
	login, err := configureLogin(catalog)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8091",
		Handler:           observe(httpapi.New(catalog, login)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("study API on", server.Addr)
	log.Fatal(server.ListenAndServe())
}
