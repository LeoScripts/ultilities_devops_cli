package utils

import (
	"encoding/base64"
	"fmt"
)

func EncodeString(s string) string {
	encode := base64.StdEncoding.EncodeToString([]byte(s))
	return encode
}

func DecodingString(s string) string {
	decode, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return fmt.Sprintln("Decoding Error: ", err)
	}
	return string(decode)
}
