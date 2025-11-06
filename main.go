package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

var movies []Movie

// Get all movies
func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}

// Get single movie
func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r, "id")

	for _, movie := range movies {
		if movie.ID == id {
			json.NewEncoder(w).Encode(movie)
			return
		}
	}

	http.Error(w, "Movie not found", http.StatusNotFound)
}

// Create a movie
func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)

	movie.ID = strconv.Itoa(rand.Intn(1000000))
	movies = append(movies, movie)

	json.NewEncoder(w).Encode(movie)
}

// Update a movie
func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r, "id")

	for index, movie := range movies {
		if movie.ID == id {
			movies = append(movies[:index], movies[index+1:]...)

			var updated Movie
			_ = json.NewDecoder(r.Body).Decode(&updated)

			updated.ID = id
			movies = append(movies, updated)
			json.NewEncoder(w).Encode(updated)
			return
		}
	}

	http.Error(w, "Movie not found", http.StatusNotFound)
}

// Delete a movie
func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := chi.URLParam(r, "id")

	for index, movie := range movies {
		if movie.ID == id {
			movies = append(movies[:index], movies[index+1:]...)
			json.NewEncoder(w).Encode("Movie deleted")
			return
		}
	}

	http.Error(w, "Movie not found", http.StatusNotFound)
}

func main() {
	r := chi.NewRouter()

	
	movies = append(movies, Movie{
		ID:   "1",
		Isbn: "438227",
		Title: "Movie One",
		Director: &Director{
			Firstname: "Shubrajit",
			Lastname:  "Dev",
		},
	})

	movies = append(movies, Movie{
		ID:   "2",
		Isbn: "454555",
		Title: "Movie Two",
		Director: &Director{
			Firstname: "Shubro",
			Lastname:  "Deb",
		},
	})

	
	r.Get("/movies", getMovies)
	r.Get("/movies/{id}", getMovie)
	r.Post("/movies", createMovie)
	r.Put("/movies/{id}", updateMovie)
	r.Delete("/movies/{id}", deleteMovie)

	fmt.Println("Server running at :8000")
	log.Fatal(http.ListenAndServe(":8000", r))
}
