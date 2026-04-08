// OpenRTB media simulator: video/audio players with pre/mid/post-roll tp_adrequest testing.
package main

import (
	"bytes"
	_ "embed"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed static/ortb_media_player.html
var ortbMediaPlayerHTML string

//go:embed static/test_media/sample_content.mp4
var sampleMP4 []byte

//go:embed static/test_media/sample.mp3
var sampleMP3 []byte

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/ortb_media_player", servePage)
	mux.HandleFunc("/v1/ortb_media_player/sample.mp4", serveMP4)
	mux.HandleFunc("/v1/ortb_media_player/sample.mp3", serveMP3)

	addr := ":" + port
	log.Printf("openrtb_testing listening on http://127.0.0.1%s/v1/ortb_media_player", addr)
	log.Fatal(http.ListenAndServe(addr, withHeaders(mux)))
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}

func servePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(ortbMediaPlayerHTML))
}

func serveMP4(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeContent(w, r, "sample_content.mp4", time.Time{}, bytes.NewReader(sampleMP4))
}

func serveMP3(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeContent(w, r, "sample.mp3", time.Time{}, bytes.NewReader(sampleMP3))
}
