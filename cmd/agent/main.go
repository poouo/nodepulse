package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type Config struct {
	PanelURL          string `json:"panel_url"`
	APIKey            string `json:"api_key"`
	PollInterval      int    `json:"poll_interval"`
	HeartbeatInterval int    `json:"heartbeat_interval"`
}

var (
	configPath string
	cfg        Config
	client     = &http.Client{Timeout: 30 * time.Second}
	serverID   int64
)

func main() {
	flag.StringVar(&configPath, "config", "", "Path to config JSON file")
	flag.Parse()

	if configPath == "" {
		// Default paths
		if runtime.GOOS == "windows" {
			configPath = `C:\ProgramData\ProbeAgent\config.json`
		} else {
			configPath = "/etc/probe-agent/config.json"
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}

	if cfg.PanelURL == "" || cfg.APIKey == "" {
		log.Fatal("panel_url and api_key are required in config")
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 2
	}
	if cfg.HeartbeatInterval <= 0 {
		cfg.HeartbeatInterval = 30
	}

	cfg.PanelURL = strings.TrimRight(cfg.PanelURL, "/")

	log.Printf("NodePulse Agent starting (panel: %s)", cfg.PanelURL)

	// Register with panel
	if err := register(); err != nil {
		log.Fatalf("Registration failed: %v", err)
	}
	log.Printf("Registered as server ID %d", serverID)

	// Main loop
	heartbeatTicker := time.NewTicker(time.Duration(cfg.HeartbeatInterval) * time.Second)
	pollTicker := time.NewTicker(time.Duration(cfg.PollInterval) * time.Second)
	defer heartbeatTicker.Stop()
	defer pollTicker.Stop()

	// Immediate first poll
	go pollCommands()

	for {
		select {
		case <-heartbeatTicker.C:
			sendHeartbeat()
		case <-pollTicker.C:
			pollCommands()
		}
	}
}

func deriveKey() []byte {
	h := sha256.Sum256([]byte(cfg.APIKey))
	return h[:]
}

func encrypt(plaintext []byte) (string, error) {
	key := deriveKey()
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

func decrypt(encoded string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	key := deriveKey()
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
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

func doRequest(method, path string, body interface{}) ([]byte, error) {
	url := cfg.PanelURL + path

	var reqBody io.Reader
	if body != nil {
		plaintext, _ := json.Marshal(body)
		encrypted, err := encrypt(plaintext)
		if err != nil {
			return nil, err
		}
		wrapper := map[string]string{"data": encrypted}
		wrapperJSON, _ := json.Marshal(wrapper)
		reqBody = bytes.NewReader(wrapperJSON)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(respData))
	}

	// Try to decrypt response
	var wrapper struct {
		Data string `json:"data"`
	}
	if json.Unmarshal(respData, &wrapper) == nil && wrapper.Data != "" {
		decrypted, err := decrypt(wrapper.Data)
		if err == nil {
			return decrypted, nil
		}
	}

	return respData, nil
}

func register() error {
	hostname, _ := os.Hostname()
	meta := map[string]interface{}{
		"os":              runtime.GOOS,
		"arch":            runtime.GOARCH,
		"num_cpu":         runtime.NumCPU(),
		"go_version":      runtime.Version(),
		"agent_version":   "1.0.0",
	}
	metaJSON, _ := json.Marshal(meta)

	req := map[string]interface{}{
		"hostname":  hostname,
		"platform":  runtime.GOOS,
		"version":   "1.0.0",
		"metadata":  string(metaJSON),
	}
	respData, err := doRequest("POST", "/api/agent/register", req)
	if err != nil {
		return err
	}
	var result struct {
		ServerID int64  `json:"server_id"`
		Status   string `json:"status"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		return err
	}
	serverID = result.ServerID
	return nil
}

func sendHeartbeat() {
	hostname, _ := os.Hostname()
	meta := map[string]interface{}{
		"hostname": hostname,
	}
	metaJSON, _ := json.Marshal(meta)
	req := map[string]interface{}{
		"status":   "online",
		"metadata": string(metaJSON),
	}
	_, err := doRequest("POST", "/api/agent/heartbeat", req)
	if err != nil {
		log.Printf("Heartbeat failed: %v", err)
	}
}

func pollCommands() {
	respData, err := doRequest("GET", "/api/agent/poll", nil)
	if err != nil {
		log.Printf("Poll failed: %v", err)
		return
	}

	var result struct {
		HasWork  bool `json:"has_work"`
		Commands []struct {
			ID          int64  `json:"id"`
			CommandText string `json:"command_text"`
			Timeout     int    `json:"timeout"`
		} `json:"commands"`
	}
	if err := json.Unmarshal(respData, &result); err != nil {
		log.Printf("Failed to parse poll response: %v", err)
		return
	}

	if !result.HasWork {
		return
	}

	for _, cmd := range result.Commands {
		executeCommand(cmd.ID, cmd.CommandText, cmd.Timeout)
	}
}

func executeCommand(id int64, cmdText string, timeout int) {
	log.Printf("Executing #%d: %s", id, cmdText)

	// Mark as started
	doRequest("POST", fmt.Sprintf("/api/agent/command/%d/start", id), map[string]string{
		"started_at": time.Now().UTC().Format("2006-01-02 15:04:05"),
	})

	// Execute
	var shell, shellFlag string
	if runtime.GOOS == "windows" {
		shell = "cmd"
		shellFlag = "/c"
	} else {
		shell = "sh"
		shellFlag = "-c"
	}

	proc := exec.Command(shell, shellFlag, cmdText)
	stdoutPipe, _ := proc.StdoutPipe()
	stderrPipe, _ := proc.StderrPipe()

	if err := proc.Start(); err != nil {
		doRequest("POST", fmt.Sprintf("/api/agent/command/%d/complete", id), map[string]interface{}{
			"exit_code":    -1,
			"stdout":       "",
			"stderr":       err.Error(),
			"completed_at": time.Now().UTC().Format("2006-01-02 15:04:05"),
		})
		return
	}

	// Stream output
	var stdoutBuf, stderrBuf bytes.Buffer
	done := make(chan struct{}, 2)

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdoutPipe.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				stdoutBuf.WriteString(chunk)
				doRequest("POST", fmt.Sprintf("/api/agent/command/%d/output", id), map[string]interface{}{
					"chunk_type": "stdout",
					"chunk_data": chunk,
				})
			}
			if err != nil {
				break
			}
		}
		done <- struct{}{}
	}()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stderrPipe.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				stderrBuf.WriteString(chunk)
				doRequest("POST", fmt.Sprintf("/api/agent/command/%d/output", id), map[string]interface{}{
					"chunk_type": "stderr",
					"chunk_data": chunk,
				})
			}
			if err != nil {
				break
			}
		}
		done <- struct{}{}
	}()

	// Wait for completion or timeout
	timer := time.After(time.Duration(timeout) * time.Second)
	exitCode := 0
	completed := make(chan error, 1)

	go func() {
		<-done
		<-done
		completed <- proc.Wait()
	}()

	select {
	case err := <-completed:
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = -1
			}
		}
	case <-timer:
		proc.Process.Kill()
		exitCode = -1
		log.Printf("Command #%d timed out after %ds", id, timeout)
	}

	doRequest("POST", fmt.Sprintf("/api/agent/command/%d/complete", id), map[string]interface{}{
		"exit_code":    exitCode,
		"stdout":       stdoutBuf.String(),
		"stderr":       stderrBuf.String(),
		"completed_at": time.Now().UTC().Format("2006-01-02 15:04:05"),
	})

	log.Printf("Command #%d completed (exit=%d)", id, exitCode)
}
