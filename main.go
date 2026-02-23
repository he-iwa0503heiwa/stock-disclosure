package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// レスポンスの型（/disclosures用）
type Disclosure struct {
	ID          string `json:"id"`
	Company     string `json:"company"`
	Ticker      string `json:"ticker"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	PublishedAt string `json:"publishedAt"`
}

func main() {
	// Cloud Run は PORT 環境変数を指定してくるので、それを優先して使う
	port := os.Getenv("PORT")
	if port == "" {
		// ローカル実行用のデフォルト
		port = "8080"
	}

	// /health: 死活監視用（"ok" を返すだけ）
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hi Masanori Kato")
	})

	// /disclosures: とりあえずダミーデータを返す
	http.HandleFunc("/disclosures", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// まだDBもファイルもないので、ベタ書きの1件だけ返す
		dummy := []Disclosure{
			{
				ID:          "dummy-1",
				Company:     "サンプル株式会社",
				Ticker:      "0000",
				Title:       "これはダミーの開示です",
				URL:         "https://example.com",
				PublishedAt: "2026-02-21T00:00:00+09:00",
			},
		}

		if err := json.NewEncoder(w).Encode(dummy); err != nil {
			// エラー時は500を返す
			log.Printf("failed to encode response: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	})

	log.Printf("listening on :%s ...", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
