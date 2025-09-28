package main

import (
	"encoding/hex"
	"log"
	"testing"
)

func TestVerify(t *testing.T) {
	secret := []byte(`It's a Secret to Everybody`)
	payload := []byte(`Hello, World!`)
	signature, _ := hex.AppendDecode([]byte{}, []byte(`757107ea0eb2509fc211221cce984b8a37570b6d7586c22c46f4379c8b043e17`))

	err := verify(secret, payload, signature)
	if err != nil {
		log.Fatal(err)
	}
}
