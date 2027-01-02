package fair

import (
	crand "crypto/rand"
	"encoding/binary"
	"math/rand/v2"
)

// dice is where all chance comes from: the secure random numbers of the operating system.
// Only what has to come out the same again has a generator of its own, such as a bingo card.
var dice = rand.New(system{})

// Several rooms can draw at the same time. That only works because system keeps nothing between two numbers, unlike the generators of rand.
type system struct{}

func (system) Uint64() uint64 {
	var b [8]byte
	crand.Read(b[:])
	return binary.LittleEndian.Uint64(b[:])
}
