package jwtissuer

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const keyID = "dune-ticket"
const issuer = "https://dune.local"

var encoding = base64.RawURLEncoding

func Run() {
	keyBytes, err := os.ReadFile("/keys/private.pem")
	if err != nil {
		log.Fatal(err)
	}
	block, _ := pem.Decode(keyBytes)
	if block == nil {
		log.Fatal("invalid private key PEM")
	}
	key, err := parseKey(block.Bytes)
	if err != nil {
		log.Fatal(err)
	}

	if len(os.Args) == 2 && os.Args[1] == "token" {
		token, err := sign(key)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(token)
		return
	}

	jwks, err := json.Marshal(map[string]any{"keys": []any{map[string]string{
		"kty": "RSA", "kid": keyID, "use": "sig", "alg": "RS256",
		"n": encoding.EncodeToString(key.N.Bytes()),
		"e": encoding.EncodeToString([]byte{1, 0, 1}),
	}}})
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwks)
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func sign(key *rsa.PrivateKey) (string, error) {
	now := time.Now().Unix()
	claims, err := json.Marshal(map[string]any{
		"iss": issuer, "sub": "ticket", "aud": "billing", "scope": "charge:create",
		"iat": now, "exp": now + 86400,
	})
	if err != nil {
		return "", err
	}
	header := []byte(`{"alg":"RS256","typ":"JWT","kid":"dune-ticket"}`)
	payload := encoding.EncodeToString(header) + "." + encoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(payload))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return payload + "." + encoding.EncodeToString(signature), nil
}

func parseKey(der []byte) (*rsa.PrivateKey, error) {
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("signing key is not RSA")
	}
	return rsaKey, nil
}
