package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

const file = "db.json"

type UserTweet struct {
    Id int `json:"id"`
    Content string `json:"content"`
}

type PostRequest struct {
    Content string `json:"content"`
}

type Hub struct {
    posts []UserTweet
}

func(h *Hub) getTweetsHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(h.posts)
}

func(h *Hub) addTweetHandler(w http.ResponseWriter, r *http.Request) {
    var tweetReq PostRequest
    err := json.NewDecoder(r.Body).Decode(&tweetReq)
    if err != nil {
	http.Error(w, "Invalid request payload", http.StatusBadRequest)
	return
    }
    newTweet := UserTweet{
	Id: len(h.posts) + 1,
	Content: tweetReq.Content,
    }
    h.posts = append(h.posts, newTweet)

    newContent, _ := json.Marshal(h.posts)
    os.WriteFile(file, newContent, 0644)

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(newTweet)
}

func main() {
    content, err := os.ReadFile(file)
    if err != nil {
        log.Fatalf("Could not read db file: %v", err)
    }

    db := []UserTweet{}
    json.Unmarshal(content, &db)
    log.Printf("Loaded %d posts from %s", len(db), file)

    hub := Hub{posts: db}

    http.HandleFunc("GET /tweets", hub.getTweetsHandler)
    http.HandleFunc("POST /tweets", hub.addTweetHandler)

    http.ListenAndServe(":8080", nil)

    newContent, _ := json.Marshal(hub.posts)
    os.WriteFile(file, newContent, 0644)
}
