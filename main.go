package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	ID           string    `json:"id"`
	OriginalURL  string    `json:"original_url"`
	ShortURL     string    `json:"short_url"`
	CreationDate time.Time `json:"creation_date"`
}

var urlDB = make(map[string]URL)

func generateShortURL(OriginalURL string) string {
	hasher := md5.New()
	hasher.Write([]byte(OriginalURL))
	data := hasher.Sum(nil)
	// fmt.Println("hasher: ", hasher)
	// fmt.Println("hasher data:", data)
	hash := hex.EncodeToString(data)
	// fmt.Println("Encoded String: ", hash)
	return hash[:8]
}

func createURL(originalURL string) string {
	shortURL := generateShortURL(originalURL)
	id := shortURL
	urlDB[id] = URL{
		ID:           id,
		OriginalURL:  originalURL,
		ShortURL:     shortURL,
		CreationDate: time.Now(),
	}
	fmt.Printf("Stored URL: ID = %s, OriginalURL = %s, ShortURL = %s\n", id, originalURL, shortURL)
	return shortURL
}

func getURL(id string) (URL, error) {
	url, ok := urlDB[id]
	if !ok {
		fmt.Printf("Error: URL with ID %s not found\n", id)
		return URL{}, errors.New("URL not found")
	}
	fmt.Printf("Found URL: ID = %s, OriginalURL = %s, ShortURL = %s\n", url.ID, url.OriginalURL, url.ShortURL)
	return url, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World! ")
}

func ShortURLHandler(w http.ResponseWriter, r *http.Request) {
	var data struct {
		URL string `json:"url"`
	}
	err := json.NewDecoder(r.Body).Decode(&data)

	if err != nil {
		http.Error(w, "Invalid Request body", http.StatusBadRequest)
		return
	}

	shortURL := createURL(data.URL)
	// fmt.Fprintf(w, shortURL)
	response := struct {
		ResponseURL string `json:"short_url"`
	}{ResponseURL: "http://localhost:3000/redirect/" + shortURL}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func redirectURL(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/redirect/"):]
	fmt.Printf("Redirecting short URL ID: %s\n", id)
	url, err := getURL(id)
	if err != nil {
		http.Error(w, "Invalid Request, Domain not found", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, url.OriginalURL, http.StatusFound)
}

func getAllURLs() []URL {
	var urls []URL
	for _, url := range urlDB {
		urls = append(urls, url)
	}
	return urls
}

// Handler to return all stored URLs in JSON format
func getAllURLsHandler(w http.ResponseWriter, r *http.Request) {
	urls := getAllURLs()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(urls)
}

func main() {
	// fmt.Println("Starting URL shortner....")
	// OriginalURL := "https://github.com/abhi07kr"
	// fmt.Println(generateShortURL(OriginalURL))

	http.HandleFunc("/shorten", ShortURLHandler)
	http.HandleFunc("/redirect/", redirectURL)
	http.HandleFunc("/all-urls", getAllURLsHandler)
	http.HandleFunc("/", handler)

	fmt.Println("Starting Server on 3000........")
	err := http.ListenAndServe(":3000", nil)

	if err != nil {
		fmt.Println("Error on starting server:", err)
	}
}
