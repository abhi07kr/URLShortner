# Go URL Shortener

A simple URL shortener built in Go. It provides REST APIs to shorten URLs, redirect using short URLs, and list all stored URLs.  
This project is meant as a practice project to learn Go's `net/http`, JSON handling, and basic in-memory data storage.

---

## Features

- Generate a short URL (8 character hash) for any given original URL.
- Redirect to the original URL using the short URL.
- Fetch all stored URLs with metadata (ID, Original URL, Short URL, Creation Date).
- Minimal and lightweight, runs with just the Go standard library.

---

## Endpoints

### 1. Shorten a URL
**POST** `/shorten`  
Request Body (JSON):
```json
{
  "url": "https://example.com"
}
```

Response:
```json
{
  "short_url": "http://localhost:3000/redirect/abcd1234"
}
```

---

### 2. Redirect
**GET** `/redirect/{id}`  
Example:
```
http://localhost:3000/redirect/abcd1234
```
This will redirect you to the original URL.

---

### 3. Get All URLs
**GET** `/all-urls`  
Response:
```json
[
  {
    "id": "abcd1234",
    "original_url": "https://example.com",
    "short_url": "abcd1234",
    "creation_date": "2025-08-24T21:30:00Z"
  }
]
```

---

## Running the Project

1. Clone this repo or copy the code into a file `main.go`.
2. Run the project:
   ```bash
   go run main.go
   ```
3. The server will start on port `3000`:
   ```
   Starting Server on 3000........
   ```

---

## Example with curl

- Shorten a URL:
  ```bash
  curl -X POST http://localhost:3000/shorten -d '{"url":"https://golang.org"}' -H "Content-Type: application/json"
  ```

- Redirect (open in browser):
  ```
  http://localhost:3000/redirect/{id}
  ```

- Get all URLs:
  ```bash
  curl http://localhost:3000/all-urls
  ```

---

## Notes

- Data is stored **in memory** (a Go map). Restarting the server clears all saved URLs.
- Uses MD5 hash of the original URL (first 8 characters) as the short URL ID.  
- For production, a persistent database and collision handling should be added.

---

## License

This project is open for anyone to use and improve, under Apache 2.0 of course.
