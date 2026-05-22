package main

import (
	"image/png"
	"net/http"
)

func RunHTTP(addr string, size int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/genflower", func(w http.ResponseWriter, r *http.Request) {
		setImageCORSHeaders(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		seed := r.URL.Query().Get("seed")
		if seed == "" {
			seed = newRandomSeed()
		}

		img, err := Generate(Options{Seed: seed, Size: size})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store, no-cache, max-age=0, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		w.Header().Set("X-Flower-Seed", seed)
		if r.Method == http.MethodHead {
			return
		}
		if err := png.Encode(w, img); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	println("listening on http://" + addr)
	return http.ListenAndServe(addr, mux)
}

func setImageCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Expose-Headers", "X-Flower-Seed")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Timing-Allow-Origin", "*")
}
