//課題[10]掲示板に不足していいる機能を補う

//改善点１：本文が空でも投稿されてしまう点
// ⇒ 解決策：本文が空の場合は投稿を拒否してエラーメッセージ表示する
//改善点２：新しい投稿が下に続くので読みづらい
// ⇒ 解決策：新着が上にくるようにshowHandler にて逆順で表示
//改善点３：本文の改行ができない
// ⇒ 解決策：textareaで改行入力し、<br> に変換して表示

package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"encoding/json"
	"time"
	"strings"
)

const logFile = "public/logs.json"

// 掲示板ログ構造体
type Log struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Body  string `json:"body"`
	CTime int64  `json:"ctime"`
}

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/bbs", showHandler)
	http.HandleFunc("/write", writeHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func showHandler(w http.ResponseWriter, r *http.Request) {

	htmlLog := ""
	logs := loadLogs()

	// 追加：新しい順に並べる
	for idx := len(logs) - 1; idx >= 0; idx-- {
		log := logs[idx]

		// 追加：本文の改行を <br> にする
		bodyHTML := html.EscapeString(log.Body)
		bodyHTML = strings.ReplaceAll(bodyHTML, "\n", "<br>")

		htmlLog += fmt.Sprintf(
			"<p>(%d) <span>%s</span>: %s --- %s</p>",
			log.ID,
			html.EscapeString(log.Name),
			bodyHTML,
			time.Unix(log.CTime, 0).Format("2006/1/2 15:04"))
	}

	// 追加：本文空の場合のエラー表示
	errMsg := ""
	if r.URL.Query().Get("err") == "empty" {
		errMsg = "<p style='color:red;'>本文が入力されていません。</p>"
	}

	htmlBody := "<html><head><style>" +
		"p { border: 1px solid silver; padding: 1em;} " +
		"span { background-color: #eef; } " +
		"</style></head><body><h1>BBS</h1>" +
		errMsg + getForm() + htmlLog + "</body></html>"

	w.Write([]byte(htmlBody))
}

func writeHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	//追加： 本文が空じゃないかチェック
	body := r.FormValue("body")
	if body == "" {
		// エラーメッセージ付きでBBSに戻す
		http.Redirect(w, r, "/bbs?err=empty", 302)
		return
	}

	var log Log
	log.Name = r.FormValue("name")
	if log.Name == "" {
		log.Name = "名無し"
	}
	log.Body = body

	logs := loadLogs()
	log.ID = len(logs) + 1
	log.CTime = time.Now().Unix()
	logs = append(logs, log)
	saveLogs(logs)

	http.Redirect(w, r, "/bbs", 302)
}

// 追加：投稿フォーム（textareaで改行入力可能）
func getForm() string {
	return "<div><form action='/write' method='get'>" +
		"名前: <input type='text' name='name'><br>" +
		"本文:<br>" +
		"<textarea name='body' rows='4' cols='50' style='width:30em;'></textarea><br>" +
		"<input type='submit' value='書込'>" +
		"</form></div><hr>"
}



func loadLogs() []Log {

	text, err := os.ReadFile(logFile)
	if err != nil {
		return make([]Log, 0)
	}

	var logs []Log
	json.Unmarshal([]byte(text), &logs)
	return logs
}

func saveLogs(logs []Log) {

	bytes, _ := json.Marshal(logs)
	os.WriteFile(logFile, bytes, 0644)
}
