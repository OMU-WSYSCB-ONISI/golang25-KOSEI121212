package main
import (
	"fmt"
	"net/http"
 	"strconv"
)

func main() {

	fmt.Println("Week 06課題")
	http.HandleFunc("/bmi", bmihandler)
	http.Handle("/", http.FileServer(http.Dir("public/")))

    fmt.Println("Server start :8080")
    if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to start server: %v", err)
	}
}


func bmihandler(w http.ResponseWriter, r *http.Request){
	// Week 06: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	if err := r.ParseForm(); err != nil {
		fmt.Println("error")
	}

	// 入力値取得 & 整数→浮動小数に変換
	h, _ := strconv.Atoi(r.FormValue("height"))
	wgt, _ := strconv.Atoi(r.FormValue("weight"))

	// cm → m へ変換
	height := float64(h) / 100.0
	weight := float64(wgt)

	// BMI計算
	bmi := weight / (height * height)

	fmt.Fprintf(w, "あなたのBMIは %.2f です\n", bmi)
}





