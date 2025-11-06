Here is a clean, beginner-friendly, well-structured **README.md** that explains **every function**, **every route**, **every important line**, **JSON encoding/decoding**, **slice deletion**, and **router flow**.

---

# ✅ **README.md — Go Movie API (Chi Router)**

A simple REST API built in Go using the **Chi router**.
This API demonstrates how to perform **CRUD operations** (Create, Read, Update, Delete) on an in-memory slice of `Movie` objects.

---

## ✅ **Project Overview**

This project is a beginner-friendly Go API that:

* Stores movie data in memory using a slice (`[]Movie`)
* Uses the `chi` router for HTTP routing
* Supports:

  * **GET /movies** → Get all movies
  * **GET /movies/{id}** → Get one movie
  * **POST /movies** → Create a movie
  * **PUT /movies/{id}** → Update a movie
  * **DELETE /movies/{id}** → Delete a movie

---

# ✅ **Data Structures**

### ### **Movie Struct**

```go
type Movie struct {
    ID       string    `json:"id"`
    Isbn     string    `json:"isbn"`
    Title    string    `json:"title"`
    Director *Director `json:"director"`
}
```

| Field    | Type      | Description                  |
| -------- | --------- | ---------------------------- |
| ID       | string    | Unique movie ID              |
| Isbn     | string    | Movie ISBN code              |
| Title    | string    | Movie name                   |
| Director | *Director | Pointer to a director struct |

---

### ### **Director Struct**

```go
type Director struct {
    Firstname string `json:"firstname"`
    Lastname  string `json:"lastname"`
}
```

Simple struct storing director details.

---

# ✅ **Routes & Handlers**

## -----------------------------

## ✅ **1. GET /movies — Get All Movies**

### **Function:**

```go
func getMovies(w http.ResponseWriter, r *http.Request)
```

### **Explanation:**

#### ✅ Set JSON response header

```go
w.Header().Set("Content-Type", "application/json")
```

#### ✅ Encode Go slice → JSON and send it

```go
json.NewEncoder(w).Encode(movies)
```

### **What it does?**

Returns ALL movies in JSON format.

---

## -----------------------------

## ✅ **2. GET /movies/{id} — Get Single Movie**

### **Function:**

```go
func getMovie(w http.ResponseWriter, r *http.Request)
```

### **Explanation:**

#### ✅ Set JSON header

```go
w.Header().Set("Content-Type", "application/json")
```

#### ✅ Get `{id}` from URL

```go
id := chi.URLParam(r, "id")
```

#### ✅ Loop through movies to find matching ID

```go
for _, movie := range movies {
    if movie.ID == id {
        json.NewEncoder(w).Encode(movie)
        return
    }
}
```

#### ✅ If not found → return 404

```go
http.Error(w, "Movie not found", http.StatusNotFound)
```

---

## -----------------------------

## ✅ **3. POST /movies — Create Movie**

### **Function:**

```go
func createMovie(w http.ResponseWriter, r *http.Request)
```

### **Explanation:**

#### ✅ Set JSON header

```go
w.Header().Set("Content-Type", "application/json")
```

#### ✅ Decode JSON → Go struct

```go
var movie Movie
_ = json.NewDecoder(r.Body).Decode(&movie)
```

#### ✅ Generate random ID

```go
movie.ID = strconv.Itoa(rand.Intn(1000000))
```

#### ✅ Store in slice

```go
movies = append(movies, movie)
```

#### ✅ Respond with created movie

```go
json.NewEncoder(w).Encode(movie)
```

---

## -----------------------------

## ✅ **4. PUT /movies/{id} — Update Movie**

### **Function:**

```go
func updateMovie(w http.ResponseWriter, r *http.Request)
```

### ✅ Explanation:

#### ✅ Set JSON header

```go
w.Header().Set("Content-Type", "application/json")
```

#### ✅ Extract movie ID from URL

```go
id := chi.URLParam(r, "id")
```

#### ✅ Search for movie by ID

```go
for index, movie := range movies {
    if movie.ID == id {
```

### ✅ Step 1: Remove old movie

```go
movies = append(movies[:index], movies[index+1:]...)
```

### 🔍 **Delete Element Explanation**

The expression:

```
movies[:index]         → elements before index  
movies[index+1:]       → elements after index  
```

Joining them removes the element at `index`.

---

### ✅ Step 2: Decode new movie JSON

```go
var updated Movie
_ = json.NewDecoder(r.Body).Decode(&updated)
```

### ✅ Step 3: Preserve the same ID

```go
updated.ID = id
```

### ✅ Step 4: Insert updated movie

```go
movies = append(movies, updated)
```

### ✅ Step 5: Return updated movie

```go
json.NewEncoder(w).Encode(updated)
return
```

---

### ✅ If ID not found → 404

```go
http.Error(w, "Movie not found", http.StatusNotFound)
```

---

## -----------------------------

## ✅ **5. DELETE /movies/{id} — Delete Movie**

### **Function:**

```go
func deleteMovie(w http.ResponseWriter, r *http.Request)
```

### ✅ Explanation:

#### ✅ Set JSON header

```go
w.Header().Set("Content-Type", "application/json")
```

#### ✅ Get the ID

```go
id := chi.URLParam(r, "id")
```

#### ✅ Find movie by index

```go
for index, movie := range movies {
    if movie.ID == id {
```

#### ✅ Remove it

```go
movies = append(movies[:index], movies[index+1:]...)
```

#### ✅ Send response

```go
json.NewEncoder(w).Encode("Movie deleted")
return
```

### ✅ If not found

```go
http.Error(w, "Movie not found", http.StatusNotFound)
```

---

# ✅ **JSON Encoding & Decoding Explanation**

### ✅ Encode (Go → JSON → client)

```go
json.NewEncoder(w).Encode(data)
```

### ✅ Decode (JSON → Go struct)

```go
json.NewDecoder(r.Body).Decode(&movie)
```

✅ Encoder converts structs to JSON
✅ Decoder converts request body JSON to Go structs

---

# ✅ **Slice Deletion Logic Explained**

Expression:

```go
append(movies[:index], movies[index+1:]...)
```

### ✅ Explanation:

1. `movies[:index]`
   → everything BEFORE the element

2. `movies[index+1:]`
   → everything AFTER the element

3. `append(a, b...)` joins them
   `b...` unpacks the slice

### ✅ Result

Element at `index` is removed.

---

# ✅ **Starting the Server**

### Router Setup:

```go
r := chi.NewRouter()
```

### Routes:

```go
r.Get("/movies", getMovies)
r.Get("/movies/{id}", getMovie)
r.Post("/movies", createMovie)
r.Put("/movies/{id}", updateMovie)
r.Delete("/movies/{id}", deleteMovie)
```

### Start Server:

```go
log.Fatal(http.ListenAndServe(":8000", r))
```

✅ Server runs on **[http://localhost:8000](http://localhost:8000)**

---

# ✅ **Sample Seed Data**

```go
movies = append(movies, Movie{
    ID: "1",
    Isbn: "438227",
    Title: "Movie One",
    Director: &Director{
        Firstname: "Shubrajit",
        Lastname: "Dev",
    },
})
```

---

# ✅ You can test the API using curl:

### Get All:

```
curl http://localhost:8000/movies
```

### Create:

```
curl -X POST http://localhost:8000/movies \
-H "Content-Type: application/json" \
-d '{"isbn":"999","title":"New Movie","director":{"firstname":"A","lastname":"B"}}'
```

---
