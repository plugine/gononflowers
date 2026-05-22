package main

import "testing"

func TestRandomSeedChanges(t *testing.T) {
	a := newRandomSeed()
	b := newRandomSeed()
	if a == b {
		t.Fatal("two generated seeds matched")
	}
}
