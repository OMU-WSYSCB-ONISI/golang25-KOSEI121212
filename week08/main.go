package main

import (
	"fmt"
	"net/http"
 	"strconv"
	"strings"
)

func main() {
	fmt.Println("Week 08課題")
	http.HandleFunc("/avg", avghandler)
	http.Handle("/", http.FileServer(http.Dir("public/")))

    fmt.Println("Server start :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to start server: %v", err)
	}
}

func avghandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}

	// 文字列を配列に変換・空白除去
	raw := strings.ReplaceAll(r.FormValue("dd"), " ", "")
	data := strings.Split(raw, ",")

	var sum int
	var cnt int
	bin := make([]int, 11) // 0–10, 11区分（100点含む）

	for _, s := range data {
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 100 {
			continue
		}
		sum += n
		cnt++

		bin[n/10]++
	}

	if cnt == 0 {
		fmt.Fprintln(w, "正しいデータを入力してください")
		return
	}

	avg := float64(sum) / float64(cnt)

	fmt.Fprintf(w, "平均値：%.2f\n\n", avg)

	// 分布(10点ごと)
	for i := 0; i < 10; i++ {
		fmt.Fprintf(w, "%2d点〜%2d点: %d\n", i*10, i*10+9, bin[i])
	}
	fmt.Fprintf(w, "100点: %d\n", bin[10])
}


