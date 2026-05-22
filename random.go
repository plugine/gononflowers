package main

import (
	"encoding/base64"
	"encoding/json"
	"math"
)

type PRNG struct {
	state uint64
}

const (
	prngP = uint64(999979)
	prngQ = uint64(999983)
	prngM = prngP * prngQ
)

func NewPRNG(seed any) *PRNG {
	p := &PRNG{}
	p.Seed(seed)
	return p
}

func (p *PRNG) Seed(seed any) {
	h := jsLikeHash(seed)
	var y uint64
	var z uint64
	for {
		y = (h + z) % prngM
		z++
		if y != 0 && y != 1 && y%prngP != 0 && y%prngQ != 0 {
			break
		}
	}
	p.state = y
	for i := 0; i < 10; i++ {
		p.Float64()
	}
}

func (p *PRNG) Float64() float64 {
	p.state = (p.state * p.state) % prngM
	return float64(p.state) / float64(prngM)
}

func (p *PRNG) Range(min, max float64) float64 {
	return min + (max-min)*p.Float64()
}

func (p *PRNG) Int(min, max int) int {
	return int(math.Floor(p.Range(float64(min), float64(max))))
}

func (p *PRNG) ChoiceFloat(values ...float64) float64 {
	return values[int(math.Floor(float64(len(values))*p.Float64()))]
}

func jsLikeHash(x any) uint64 {
	b, err := json.Marshal(x)
	if err != nil {
		b = []byte("{}")
	}
	enc := base64.StdEncoding.EncodeToString(b)
	var z uint64
	var mul uint64 = 1
	for i := 0; i < len(enc); i++ {
		z += uint64(enc[i]) * mul
		mul *= 128
	}
	return z
}
