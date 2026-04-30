package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"rockpaperscissor/rps"
	"strconv"
)

const port = ":8080"

// homePage loads and displays the main game page.
func homePage(w http.ResponseWriter, r *http.Request) {
	// Only allow the root page to be opened here.
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		log.Println("template error:", err)
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, nil); err != nil {
		log.Println("template execute error:", err)
		http.Error(w, "Unable to display page", http.StatusInternalServerError)
	}
}

// playHandler receives the player's choice and returns the round result as JSON.
func playHandler(w http.ResponseWriter, r *http.Request) {
	choiceValue := r.URL.Query().Get("c")

	playerChoice, err := strconv.Atoi(choiceValue)
	if err != nil || playerChoice < rps.Rock || playerChoice > rps.Scissors {
		http.Error(w, "Invalid choice", http.StatusBadRequest)
		return
	}

	result := rps.PlayRound(playerChoice)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Println("json encode error:", err)
	}
}

func main() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/play", playHandler)

	log.Println("Starting web server on port", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("server error:", err)
	}
}
