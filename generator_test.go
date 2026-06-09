package main

import (
	"bytes"
	"testing"
	"time"
)

func TestRandomSeedChanges(t *testing.T) {
	a := newRandomSeed()
	b := newRandomSeed()
	if a == b {
		t.Fatal("two generated seeds matched")
	}
}

func TestGenerateDeterministicSeed(t *testing.T) {
	a, err := Generate(Options{Seed: "deterministic", Size: 256})
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(Options{Seed: "deterministic", Size: 256})
	if err != nil {
		t.Fatal(err)
	}
	if a.Bounds() != b.Bounds() {
		t.Fatalf("bounds differ: %v != %v", a.Bounds(), b.Bounds())
	}
	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				t.Fatalf("pixel differs at %d,%d", x, y)
			}
		}
	}
}

func TestParseCLIHTTPBufferDefault(t *testing.T) {
	cfg, err := parseCLI([]string{"--http", "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPBuffer != defaultHTTPBufferSize {
		t.Fatalf("HTTPBuffer = %d, want %d", cfg.HTTPBuffer, defaultHTTPBufferSize)
	}
}

func TestParseCLIHTTPBufferValue(t *testing.T) {
	cfg, err := parseCLI([]string{"--http=127.0.0.1:0", "--http-buffer=3"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPBuffer != 3 {
		t.Fatalf("HTTPBuffer = %d, want 3", cfg.HTTPBuffer)
	}
}

func TestParseCLIHTTPBufferRejectsNegative(t *testing.T) {
	if _, err := parseCLI([]string{"--http=127.0.0.1:0", "--http-buffer=-1"}); err == nil {
		t.Fatal("expected negative --http-buffer to fail")
	}
}

func TestFlowerBufferTake(t *testing.T) {
	buf := &flowerBuffer{ch: make(chan preparedFlower, 1)}
	if _, ok := buf.take(); ok {
		t.Fatal("empty buffer returned an item")
	}

	want := preparedFlower{seed: "seed", png: []byte{1, 2, 3}}
	buf.ch <- want
	got, ok := buf.take()
	if !ok {
		t.Fatal("buffer did not return queued item")
	}
	if got.seed != want.seed || !bytes.Equal(got.png, want.png) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestFlowerBufferNilSafe(t *testing.T) {
	var buf *flowerBuffer
	if _, ok := buf.take(); ok {
		t.Fatal("nil buffer returned an item")
	}
	buf.stop() // must not panic on a nil buffer
}

func TestFlowerBufferStopUnblocksFill(t *testing.T) {
	buf := &flowerBuffer{
		ch:   make(chan preparedFlower), // unbuffered: fill blocks on send
		done: make(chan struct{}),
		generate: func() (preparedFlower, error) {
			return preparedFlower{seed: "x"}, nil
		},
	}

	exited := make(chan struct{})
	go func() {
		buf.fill()
		close(exited)
	}()

	buf.stop()

	select {
	case <-exited:
	case <-time.After(2 * time.Second):
		t.Fatal("fill did not exit after stop")
	}
}
