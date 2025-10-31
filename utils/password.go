package utils

import (
	"encoding/base64"
	"log"
	"math/rand"
	"time"
)

func GeneratePassword(sizePassword int) string {
	rand.Seed(time.Now().UnixNano()) // o time em epoch
	if sizePassword < 8 {
		log.Println("Mininum size word of 8 caraters")
		return ""
	}
	b := make([]byte, sizePassword)
	if _, err := rand.Read(b); err != nil {
		log.Println("Genering password error")
		return ""
	}
	return base64.StdEncoding.EncodeToString(b)
}
