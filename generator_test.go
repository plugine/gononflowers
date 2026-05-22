package main

import "testing"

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
