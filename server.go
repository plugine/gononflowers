package main

import (
	"bytes"
	"image/png"
	"log"
	"net/http"
	"strconv"
	"time"
)

const defaultHTTPBufferSize = 10

type preparedFlower struct {
	seed string
	png  []byte
}

type flowerBuffer struct {
	ch       chan preparedFlower
	generate func() (preparedFlower, error)
}

func newFlowerBuffer(size int, imageSize int) *flowerBuffer {
	if size <= 0 {
		return nil
	}
	buf := &flowerBuffer{
		ch: make(chan preparedFlower, size),
		generate: func() (preparedFlower, error) {
			return generatePreparedFlower(newRandomSeed(), imageSize)
		},
	}
	go buf.fill()
	return buf
}

func (b *flowerBuffer) fill() {
	for {
		flower, err := b.generate()
		if err != nil {
			log.Printf("failed to pre-generate flower: %v", err)
			time.Sleep(time.Second)
			continue
		}
		b.ch <- flower
	}
}

func (b *flowerBuffer) take() (preparedFlower, bool) {
	if b == nil {
		return preparedFlower{}, false
	}
	select {
	case flower := <-b.ch:
		return flower, true
	default:
		return preparedFlower{}, false
	}
}

func generatePreparedFlower(seed string, size int) (preparedFlower, error) {
	img, err := Generate(Options{Seed: seed, Size: size})
	if err != nil {
		return preparedFlower{}, err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return preparedFlower{}, err
	}
	return preparedFlower{seed: seed, png: out.Bytes()}, nil
}

func RunHTTP(addr string, size int) error {
	return RunHTTPWithBuffer(addr, size, defaultHTTPBufferSize)
}

func RunHTTPWithBuffer(addr string, size int, bufferSize int) error {
	buffer := newFlowerBuffer(bufferSize, size)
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
		var flower preparedFlower
		if seed == "" {
			var ok bool
			flower, ok = buffer.take()
			if !ok {
				var err error
				flower, err = generatePreparedFlower(newRandomSeed(), size)
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}
			seed = flower.seed
		} else {
			var err error
			flower, err = generatePreparedFlower(seed, size)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", strconv.Itoa(len(flower.png)))
		w.Header().Set("Cache-Control", "no-store, no-cache, max-age=0, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		w.Header().Set("X-Flower-Seed", seed)
		if r.Method == http.MethodHead {
			return
		}
		if _, err := w.Write(flower.png); err != nil {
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
