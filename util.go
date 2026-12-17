package main

import (
	"math/rand/v2"
	"unsafe"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const (
	letterIdxBits = 6                    // 6 bits to represent a letter index (64 combinations)
	letterIdxMask = 1<<letterIdxBits - 1 // All 1-bits, as many as letterIdxBits (00111111 = 63)
)

func RandString6() string {
	// 1. Six bytes for the key. They escape to the heap because the returned
	// string shares this backing array.
	b := make([]byte, 6)

	// 2. One 64-bit random value supplies all six 6-bit indexes.
	cache := rand.Uint64()

	// 3. Map each 6-bit index (0-63) onto the 62-letter alphabet. Indexes 62
	// and 63 wrap to 'a' and 'b', so those two letters are slightly more likely.
	// Character 1
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[0] = letterBytes[idx]
	} else {
		b[0] = letterBytes[idx%len(letterBytes)]
	}
	cache >>= letterIdxBits
	// Character 2
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[1] = letterBytes[idx]
	} else {
		b[1] = letterBytes[idx%len(letterBytes)]
	}
	cache >>= letterIdxBits
	// Character 3
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[2] = letterBytes[idx]
	} else {
		b[2] = letterBytes[idx%len(letterBytes)]
	}
	cache >>= letterIdxBits
	// Character 4
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[3] = letterBytes[idx]
	} else {
		b[3] = letterBytes[idx%len(letterBytes)]
	}
	cache >>= letterIdxBits
	// Character 5
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[4] = letterBytes[idx]
	} else {
		b[4] = letterBytes[idx%len(letterBytes)]
	}
	cache >>= letterIdxBits
	// Character 6
	if idx := int(cache & letterIdxMask); idx < len(letterBytes) {
		b[5] = letterBytes[idx]
	} else {
		b[5] = letterBytes[idx%len(letterBytes)]
	}

	// 4. Reuse b as the string's storage instead of copying it.
	return unsafe.String(&b[0], len(b))
}
