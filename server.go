package main

import (
	"bytes"
	"context"
	"image/png"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

const defaultHTTPBufferSize = 10

type preparedFlower struct {
	seed string
	png  []byte
}

type flowerBuffer struct {
	ch       chan preparedFlower
	done     chan struct{}
	generate func() (preparedFlower, error)
}

func newFlowerBuffer(size int, imageSize int) *flowerBuffer {
	if size <= 0 {
		return nil
	}
	buf := &flowerBuffer{
		ch:   make(chan preparedFlower, size),
		done: make(chan struct{}),
		generate: func() (preparedFlower, error) {
			return generatePreparedFlower(newRandomSeed(), imageSize)
		},
	}
	go buf.fill()
	return buf
}

func (b *flowerBuffer) fill() {
	const (
		baseBackoff = time.Second
		maxBackoff  = 30 * time.Second
	)
	backoff := baseBackoff
	for {
		flower, err := b.generate()
		if err != nil {
			log.Printf("failed to pre-generate flower (retrying in %s): %v", backoff, err)
			select {
			case <-b.done:
				return
			case <-time.After(backoff):
			}
			if backoff < maxBackoff {
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			}
			continue
		}
		backoff = baseBackoff
		select {
		case b.ch <- flower:
		case <-b.done:
			return
		}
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

// stop signals the fill goroutine to exit. Safe to call on a nil buffer and
// must be called at most once.
func (b *flowerBuffer) stop() {
	if b == nil {
		return
	}
	close(b.done)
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
	defer buffer.stop()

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

		// HEAD responses carry no body, so skip generation entirely: there is
		// no point draining a pre-generated flower (or burning CPU on a fresh
		// one) only to discard it. The endpoint is non-deterministic, so a
		// Content-Length here would not predict the matching GET anyway.
		if r.Method == http.MethodHead {
			writeImageHeaders(w, seed)
			return
		}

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

		writeImageHeaders(w, seed)
		w.Header().Set("Content-Length", strconv.Itoa(len(flower.png)))
		if _, err := w.Write(flower.png); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	srv := &http.Server{Addr: addr, Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	println("listening on http://" + addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func writeImageHeaders(w http.ResponseWriter, seed string) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store, no-cache, max-age=0, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
	if seed != "" {
		w.Header().Set("X-Flower-Seed", seed)
	}
}

func setImageCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	w.Header().Set("Access-Control-Expose-Headers", "X-Flower-Seed")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Timing-Allow-Origin", "*")
}
