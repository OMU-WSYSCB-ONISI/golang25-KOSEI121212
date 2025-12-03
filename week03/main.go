package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

func main() {

	fmt.Println("Week 03 課題")
	fmt.Println("Server start :8080")

	http.HandleFunc("/webfortune", fortuneHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to start server: %v", err)
	}
}

func fortuneHandler(w http.ResponseWriter, r *http.Request) {

	fortunes := []string{
		"大吉",
		"中吉",
		"小吉",
		"吉",
		"末吉",
		"凶",
		"大凶",
	}

	seed := time.Now().UnixNano()
	random := rand.New(rand.NewSource(seed))


	result := fortunes[random.Intn(len(fortunes))]

	fmt.Fprintf(w, "あなたの今日の運勢は…「%s」です！", result)
}

