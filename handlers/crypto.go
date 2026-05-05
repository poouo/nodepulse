package handlers

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	"github.com/poouo/nodepulse/database"
)

// SHA256Hash returns hex-encoded SHA-256 hash of input
func SHA256Hash(input string) string {
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

// deriveKey derives a 32-byte AES key from an API key string using SHA-256
func deriveKey(apiKey string) []byte {
	h := sha256.Sum256([]byte(apiKey))
	return h[:]
}

// encryptPayload encrypts JSON data with AES-256-GCM using the given key
func encryptPayload(plaintext []byte, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decryptPayload decrypts AES-256-GCM encrypted data
func decryptPayload(encoded string, key []byte) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, err
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// EncryptResponse encrypts a JSON response for an agent
func EncryptResponse(w http.ResponseWriter, data interface{}, apiKey string) {
	plaintext, _ := json.Marshal(data)
	key := deriveKey(apiKey)
	encrypted, err := encryptPayload(plaintext, key)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "encryption failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"data": encrypted})
}

// DecryptAgentBody decrypts the body of an agent request
func DecryptAgentBody(r *http.Request, apiKey string) ([]byte, error) {
	var wrapper struct {
		Data string `json:"data"`
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	// Try to parse as encrypted wrapper
	if err := json.Unmarshal(body, &wrapper); err == nil && wrapper.Data != "" {
		key := deriveKey(apiKey)
		return decryptPayload(wrapper.Data, key)
	}
	// Fallback: plaintext (backward compatible)
	return body, nil
}

// EncryptedAgentHandler wraps an agent handler to support encrypted payloads
func EncryptedAgentHandler(fn func(w http.ResponseWriter, r *http.Request, body []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing api key"})
			return
		}

		// Decrypt body if needed
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cannot read body"})
			return
		}
		r.Body.Close()

		// Try encrypted first
		var wrapper struct {
			Data string `json:"data"`
		}
		if json.Unmarshal(body, &wrapper) == nil && wrapper.Data != "" {
			key := deriveKey(apiKey)
			decrypted, err := decryptPayload(wrapper.Data, key)
			if err == nil {
				body = decrypted
			}
		}

		// Replace body for downstream handler
		r.Body = io.NopCloser(bytes.NewReader(body))
		fn(w, r, body)
	}
}

// ServerAPIKey returns the API key for a server by ID
func ServerAPIKey(serverID int64) string {
	db := database.Get()
	var key string
	db.QueryRow("SELECT api_key FROM servers WHERE id = ?", serverID).Scan(&key)
	return key
}
