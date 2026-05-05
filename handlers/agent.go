package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/poouo/nodepulse/database"
	"github.com/poouo/nodepulse/middleware"
)

// Scripts holds embedded install/uninstall script templates
var Scripts map[string]string

type registerRequest struct {
	Hostname  string `json:"hostname"`
	IPAddress string `json:"ip_address"`
	Platform  string `json:"platform"`
	Version   string `json:"version"`
	Metadata  string `json:"metadata"`
}

func AgentRegister(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	db := database.Get()
	meta := req.Metadata
	if meta == "" {
		meta = "{}"
	}
	_, err := db.Exec(`UPDATE servers SET hostname = ?, ip_address = ?, platform = ?,
		agent_version = ?, metadata = ?, status = 'online', last_heartbeat = datetime('now'),
		updated_at = datetime('now') WHERE id = ?`,
		req.Hostname, req.IPAddress, req.Platform, req.Version, meta, srv.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "register failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"server_id": srv.ID, "status": "registered"})
}

type heartbeatRequest struct {
	Status   string `json:"status"`
	Metadata string `json:"metadata"`
}

func AgentHeartbeat(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}

	var req heartbeatRequest
	json.NewDecoder(r.Body).Decode(&req)

	db := database.Get()
	status := req.Status
	if status == "" {
		status = "online"
	}
	if req.Metadata != "" {
		db.Exec(`UPDATE servers SET status = ?, metadata = ?, last_heartbeat = datetime('now'),
			updated_at = datetime('now') WHERE id = ?`, status, req.Metadata, srv.ID)
	} else {
		db.Exec(`UPDATE servers SET status = ?, last_heartbeat = datetime('now'),
			updated_at = datetime('now') WHERE id = ?`, status, srv.ID)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true, "server_status": status})
}

func AgentPoll(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}

	db := database.Get()
	rows, err := db.Query(`SELECT id, command_text, timeout FROM commands
		WHERE server_id = ? AND status = 'pending' ORDER BY created_at ASC LIMIT 10`, srv.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	defer rows.Close()

	type pendingCmd struct {
		ID          int64  `json:"id"`
		CommandText string `json:"command_text"`
		Timeout     int    `json:"timeout"`
	}
	cmds := []pendingCmd{}
	for rows.Next() {
		var c pendingCmd
		rows.Scan(&c.ID, &c.CommandText, &c.Timeout)
		cmds = append(cmds, c)
	}

	hasWork := len(cmds) > 0
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"has_work": hasWork,
		"commands": cmds,
	})
}

type commandStartRequest struct {
	StartedAt string `json:"started_at"`
}

func AgentCommandStart(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	var req commandStartRequest
	json.NewDecoder(r.Body).Decode(&req)
	startedAt := req.StartedAt
	if startedAt == "" {
		startedAt = "datetime('now')"
	}

	db := database.Get()
	var cmdServerID int64
	err := db.QueryRow("SELECT server_id FROM commands WHERE id = ?", id).Scan(&cmdServerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "command not found"})
		return
	}
	if cmdServerID != srv.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "command belongs to different server"})
		return
	}

	db.Exec(`UPDATE commands SET status = 'running', started_at = ? WHERE id = ?`, startedAt, id)
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

type commandOutputRequest struct {
	ChunkType   string `json:"chunk_type"`
	ChunkData   string `json:"chunk_data"`
	SequenceNum int    `json:"sequence_num"`
}

func AgentCommandOutput(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	var req commandOutputRequest
	json.NewDecoder(r.Body).Decode(&req)

	db := database.Get()
	col := "stdout"
	if req.ChunkType == "stderr" {
		col = "stderr"
	}
	var current string
	db.QueryRow("SELECT COALESCE("+col+",'') FROM commands WHERE id = ? AND server_id = ?", id, srv.ID).Scan(&current)
	db.Exec("UPDATE commands SET "+col+" = ? WHERE id = ? AND server_id = ?", current+req.ChunkData, id, srv.ID)
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

type commandCompleteRequest struct {
	ExitCode    int    `json:"exit_code"`
	Stdout      string `json:"stdout"`
	Stderr      string `json:"stderr"`
	CompletedAt string `json:"completed_at"`
}

func AgentCommandComplete(w http.ResponseWriter, r *http.Request) {
	srv := middleware.ServerFromContext(r.Context())
	if srv == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "unauthorized"})
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)

	var req commandCompleteRequest
	json.NewDecoder(r.Body).Decode(&req)

	db := database.Get()
	var cmdServerID int64
	err := db.QueryRow("SELECT server_id FROM commands WHERE id = ?", id).Scan(&cmdServerID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "command not found"})
		return
	}
	if cmdServerID != srv.ID {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "command belongs to different server"})
		return
	}

	status := "completed"
	if req.ExitCode != 0 {
		status = "failed"
	}
	completedAt := req.CompletedAt
	if completedAt == "" {
		completedAt = "datetime('now')"
	}

	if req.Stdout != "" || req.Stderr != "" {
		db.Exec(`UPDATE commands SET status = ?, exit_code = ?, stdout = ?, stderr = ?,
			completed_at = ? WHERE id = ?`,
			status, req.ExitCode, req.Stdout, req.Stderr, completedAt, id)
	} else {
		db.Exec(`UPDATE commands SET status = ?, exit_code = ?,
			completed_at = ? WHERE id = ?`,
			status, req.ExitCode, completedAt, id)
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"ok": true})
}

func AgentInstallScript(w http.ResponseWriter, r *http.Request) {
	serveScriptTemplate(w, r, "install.sh")
}

func AgentUninstallScript(w http.ResponseWriter, r *http.Request) {
	serveStaticScript(w, "uninstall.sh")
}

func AgentInstallPs1(w http.ResponseWriter, r *http.Request) {
	serveScriptTemplate(w, r, "install.ps1")
}

func AgentUninstallPs1(w http.ResponseWriter, r *http.Request) {
	serveStaticScript(w, "uninstall.ps1")
}

func serveScriptTemplate(w http.ResponseWriter, r *http.Request, name string) {
	q := r.URL.Query()
	serverID := q.Get("server_id")
	panelURL := q.Get("panel_url")

	if serverID == "" || panelURL == "" {
		http.Error(w, "missing server_id or panel_url", http.StatusBadRequest)
		return
	}

	tmpl, ok := Scripts[name]
	if !ok {
		http.Error(w, "script not found", http.StatusNotFound)
		return
	}

	script := strings.ReplaceAll(tmpl, "{{PANEL_URL}}", panelURL)
	script = strings.ReplaceAll(script, "{{SERVER_ID}}", serverID)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(script))
}

func serveStaticScript(w http.ResponseWriter, name string) {
	script, ok := Scripts[name]
	if !ok {
		http.Error(w, "script not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(script))
}
