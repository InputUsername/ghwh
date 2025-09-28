package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

var ErrVerify = errors.New(`signature does not match`)

func verify(secret, payload, signature []byte) error {
	mac := hmac.New(sha256.New, secret)
	_, err := mac.Write(payload)
	if err != nil {
		return err
	}
	expected := mac.Sum(nil)
	if !hmac.Equal(signature, expected) {
		return ErrVerify
	}
	return nil
}
