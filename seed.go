package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

func newRandomSeed() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
