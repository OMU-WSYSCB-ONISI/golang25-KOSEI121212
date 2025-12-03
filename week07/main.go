package main

import (
	"fmt"
	"net/http"
 	"strconv"
)

func main() {
	fmt.Println("Week 07課題")
	http.HandleFunc("/cal02", calmdhandler)
	http.Handle("/", http.FileServer(http.Dir("public/")))

    fmt.Println("Server start :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to start server: %v", err)
	}
}

func calmdhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	op := r.FormValue("cal1") // + - * /

	switch op {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		if y == 0 {
			fmt.Fprintln(w, "0で割ることはできません")
			return
		}
		fmt.Fprintln(w, x/y)
	default:
		fmt.Fprintln(w, "演算子が不正です")
	}
}
	// 以下に実装してください


