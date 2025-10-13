package shortid

import (
	"crypto/rand"
	"encoding/base64"
	"log"
)

func Generate() string {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		log.Printf("rand.Read failed: %v", err)
		return "fallback"
	}
	id := base64.RawURLEncoding.EncodeToString(buf)
	if len(id) < 8 {
		id += "0"
	}
	return id[:8]
}
