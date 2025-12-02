package main

import (
 "fmt"
 "runtime"
 "net/http"
 "strconv"
)
func main() {
 fmt.Printf("Go version: %s\n", runtime.Version())
 http.Handle("/", http.FileServer(http.Dir("public/")))
 http.HandleFunc("/fdump", fdump)
 http.HandleFunc("/bmi", bmiHandler)

 fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
	 fmt.Printf("Failed to launch server: %v", err)
	}
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	// フォームはマップとして利用でき以下で内容を確認できる．
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}


func bmiHandler(w http.ResponseWriter, r *http.Request) {
 if err := r.ParseForm(); err != nil {
  fmt.Println("errorだよ")
 }
 weight, _ := strconv.Atoi(r.FormValue("w"))
 height, _ := strconv.Atoi(r.FormValue("h"))

// cmからmに変換
 hm := float64(height) / 100.0

// BMI 計算
 bmi := float64(weight) / (hm * hm)

// 出力
 fmt.Fprintf(w, "あなたのBMI値は %.2fです。", bmi)
}
