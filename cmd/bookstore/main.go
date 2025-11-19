package main;

import (
	"encoding/json"
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Book struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Author string `json:"author"`
}

var books = []Book{
	{ID: "1", Title: "The Go Gopher", Author: "Jane Doe"},
	{ID: "2", Title: "Chi Router Magic", Author: "John Smith"},
}

func listBooks(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

func getBook(w http.ResponseWriter, r* http.Request){
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	for _, book := range books {
		if book.ID == idParam {
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, "Book Not Found", 404)
}

func createBook(w http.ResponseWriter, r* http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newBook Book
	err := json.NewDecoder(r.Body).Decode(&newBook)

	if err != nil {
		http.Error(w, "Invalid Input", 400)
		return
	}

	books = append(books, newBook)
	json.NewEncoder(w).Encode(newBook)
}

func updateBook(w http.ResponseWriter, r* http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var updatedBook Book

	idParam := chi.URLParam(r, "id")
	err := json.NewDecoder(r.Body).Decode(&updatedBook)

	if err != nil {
		http.Error(w, "Invalid Input", 400)
	}

	for i, book := range books {
		if book.ID == idParam {
			books[i] = updatedBook
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}
	http.Error(w, "Book Not Found", 404)
}

func deleteBook(w http.ResponseWriter, r* http.Request) {
	idParam := chi.URLParam(r, "id")
	for i, book := range books {
		if book.ID == idParam {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(200)
			w.Write([]byte("Book Deleted"))
			return
		}
	}
	http.Error(w, "Book Not Found", 404)
}

func main(){
	r := chi.NewRouter()
	
	r.Use(middleware.Logger)

	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Welcome to the Bookstore!"))
	})

	r.Get("/books", listBooks)

	r.Get("/books/{id}", getBook)

	r.Post("/books", createBook)

	r.Put("/books/{id}", updateBook)

	r.Delete("/books/{id}", deleteBook)

	println("Server started at port 3000")
	http.ListenAndServe(":3000", r)
}
