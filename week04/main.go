package main

import (
    "fmt"
    "net/http"
    "time"
)

func main() {

    http.HandleFunc("/info", infoHandler)

	fmt.Println("Week 04課題")
    fmt.Println("Server start :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to start server: %v", err)
	}
}

func infoHandler(w http.ResponseWriter, r *http.Request) {

    // 時刻（JST）
    jst, _ := time.LoadLocation("Asia/Tokyo")
    now := time.Now().In(jst).Format("2006年01月02日 15:04:05")

    // User-Agent（ブラウザ情報）
    ua := r.Header["User-Agent"][0]

    fmt.Fprintf(w, "今の時刻は %s で、利用しているブラウザは「%s」です。", now, ua)
}

