package main;

import (
	"net/http"
	"github.com/go-chi/chi/v5"
)

func main(){
	r := chi.NewRouter()
	
	r.Get("/", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Welcome to the Bookstore!"))
	})

	println("Server started at port 3000")
	http.ListenAndServe(":3000", r)
}
