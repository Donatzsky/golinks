package main

import (
	"log"
	"net/http"
	"strconv"
)

type config struct {
	port int
}

func main() {
	conf := config{
		port: 4000,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /admin", admin)
	mux.HandleFunc("POST /link/add", linkAdd)
	mux.HandleFunc("POST /link/delete/{id}", linkDel)
	mux.HandleFunc("POST /link/modify/{id}", linkMod)

	log.Print("starting server")

	err := http.ListenAndServe(":"+strconv.Itoa(conf.port), mux)
	log.Fatal(err)
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hi again"))
}

func admin(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Admin page"))
}

func linkAdd(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Add link"))
}

func linkDel(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Delete link"))
}

func linkMod(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Modify link"))
}
