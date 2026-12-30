package web

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
)

// senderHasher convierte la IP de quien escribe en una huella anónima. La
// clave se renueva al reiniciar, así que la huella no permite volver a la IP.
type senderHasher struct {
	key        []byte
	trustProxy bool
}

func newSenderHasher(trustProxy bool) *senderHasher {
	key := make([]byte, 32)
	rand.Read(key)
	return &senderHasher{key: key, trustProxy: trustProxy}
}

func (s *senderHasher) hash(r *http.Request) string {
	digest := hmac.New(sha256.New, s.key)
	digest.Write([]byte(s.clientIP(r)))
	return hex.EncodeToString(digest.Sum(nil))
}

func (s *senderHasher) clientIP(r *http.Request) string {
	if s.trustProxy {
		// El último valor lo agrega nuestro proxy; los anteriores los
		// puede inventar cualquiera.
		hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if last := strings.TrimSpace(hops[len(hops)-1]); last != "" {
			return last
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
