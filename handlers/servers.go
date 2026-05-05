package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/poouo/nodepulse/database"
)

type ServerJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Hostname       string `json:"hostname"`
	IPAddress      string `json:"ip_address,omitempty"`
	Platform       string `json:"platform"`
	Status         string `json:"status"`
	AgentVersion   string `json:"agent_version,omitempty"`
	LastHeartbeat  string `json:"last_heartbeat,omitempty"`
	Metadata       string `json:"metadata"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	ApiKey         string `json:"api_key,omitempty"`
}

func generateAPIKey() string {
	b := make([]byte, 24)
	rand.Read(b)
	return "sk-" + hex.EncodeToString(b)
}

func ListServers(w http.ResponseWriter, r *http.Request) {
	db := database.Get()
	rows, err := db.Query(`SELECT id, name, hostname, COALESCE(ip_address,''), platform, status,
		COALESCE(agent_version,''), COALESCE(last_heartbeat,''), metadata, created_at, updated_at
		FROM servers ORDER BY updated_at DESC`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	defer rows.Close()

	servers := []ServerJSON{}
	for rows.Next() {
		var s ServerJSON
		rows.Scan(&s.ID, &s.Name, &s.Hostname, &s.IPAddress, &s.Platform,
			&s.Status, &s.AgentVersion, &s.LastHeartbeat, &s.Metadata, &s.CreatedAt, &s.UpdatedAt)
		servers = append(servers, s)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"servers": servers, "total": len(servers)})
}

func GetServer(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	db := database.Get()
	var s ServerJSON
	err := db.QueryRow(`SELECT id, name, hostname, COALESCE(ip_address,''), platform, status,
		COALESCE(agent_version,''), COALESCE(last_heartbeat,''), metadata, created_at, updated_at
		FROM servers WHERE id = ?`, id).
		Scan(&s.ID, &s.Name, &s.Hostname, &s.IPAddress, &s.Platform,
			&s.Status, &s.AgentVersion, &s.LastHeartbeat, &s.Metadata, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "server not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"server": s})
}

type createServerRequest struct {
	Name     string `json:"name"`
	Hostname string `json:"hostname"`
	Platform string `json:"platform"`
}

func CreateServer(w http.ResponseWriter, r *http.Request) {
	var req createServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Name == "" || req.Hostname == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name and hostname required"})
		return
	}
	if req.Platform == "" {
		req.Platform = "linux"
	}

	apiKey := generateAPIKey()
	db := database.Get()
	result, err := db.Exec(`INSERT INTO servers (name, hostname, platform, api_key) VALUES (?, ?, ?, ?)`,
		req.Name, req.Hostname, req.Platform, apiKey)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "hostname already exists"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "create failed"})
		return
	}
	id, _ := result.LastInsertId()

	var s ServerJSON
	db.QueryRow(`SELECT id, name, hostname, platform, status, api_key, created_at, updated_at
		FROM servers WHERE id = ?`, id).
		Scan(&s.ID, &s.Name, &s.Hostname, &s.Platform, &s.Status, &s.ApiKey, &s.CreatedAt, &s.UpdatedAt)
	writeJSON(w, http.StatusCreated, map[string]interface{}{"server": s})
}

type updateServerRequest struct {
	Name string `json:"name"`
}

func UpdateServer(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var req updateServerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	db := database.Get()
	_, err := db.Exec("UPDATE servers SET name = ?, updated_at = datetime('now') WHERE id = ?", req.Name, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "update failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "updated"})
}

func DeleteServer(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	db := database.Get()
	_, err := db.Exec("DELETE FROM servers WHERE id = ?", id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "delete failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}

func RotateServerKey(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	newKey := generateAPIKey()
	db := database.Get()
	_, err := db.Exec("UPDATE servers SET api_key = ?, updated_at = datetime('now') WHERE id = ?", newKey, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "key rotation failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"api_key": newKey})
}
