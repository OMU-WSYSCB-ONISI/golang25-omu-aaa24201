package main

import (
 "fmt"
 "runtime"
 "net/http"
 "strconv"
"strings"
)
func main() {
 fmt.Printf("Go version: %s\n", runtime.Version())
 http.Handle("/", http.FileServer(http.Dir("public/")))
 http.HandleFunc("/fdump", fdump)
 http.HandleFunc("/avg", avgHandler)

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


func avgHandler(w http.ResponseWriter, r *http.Request) {
 if err := r.ParseForm(); err != nil {
  fmt.Println("errorだよ")
 }
dd := r.FormValue("dd")
    if dd == "" {
        fmt.Fprintln(w, "データがありません")
        return
    }

    // カンマで分割
    parts := strings.Split(dd, ",")

    var scores []int
    total := 0

    for _, p := range parts {
        v, err := strconv.Atoi(strings.TrimSpace(p))
        if err != nil || v < 0 || v > 100 {
            fmt.Fprintf(w, "不正な得点があります: %s", p)
            return
        }
        scores = append(scores, v)
        total += v
    }

    // 平均計算
    avg := float64(total) / float64(len(scores))

    // 分布(0–9, 10–19, …, 90–99, 100)
    dist := make([]int, 11)
    for _, s := range scores {
        idx := s / 10
        if idx > 10 {
            idx = 10
        }
        dist[idx]++
    }


    labels := []string{
        "0–9", "10–19", "20–29", "30–39", "40–49",
        "50–59", "60–69", "70–79", "80–89", "90–99", "100",
    }

    // 表示
    fmt.Fprintf(w, "平均と分布")
 fmt.Fprintf(w, "平均：%.2f\n", avg)
fmt.Fprintf(w, "得点分布\n")
for i, count := range dist {
    fmt.Fprintf(w, "%s : %d\n", labels[i], count)
}
}
