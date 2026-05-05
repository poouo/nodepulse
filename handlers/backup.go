package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/poouo/nodepulse/database"
)

type BackupData struct {
	Version    string                   `json:"version"`
	ExportedAt string                   `json:"exported_at"`
	Data       map[string]interface{}   `json:"data"`
}

func ExportBackup(w http.ResponseWriter, r *http.Request) {
	db := database.Get()
	data := map[string]interface{}{}

	// servers
	servers := []map[string]interface{}{}
	rows, _ := db.Query("SELECT id, name, hostname, COALESCE(ip_address,''), platform, api_key, status, COALESCE(agent_version,''), COALESCE(last_heartbeat,''), metadata, created_at, updated_at FROM servers")
	if rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id int64
			var name, hostname, ip, platform, apiKey, status, agentVer, lastHb, meta, ca, ua string
			rows.Scan(&id, &name, &hostname, &ip, &platform, &apiKey, &status, &agentVer, &lastHb, &meta, &ca, &ua)
			servers = append(servers, map[string]interface{}{
				"id": id, "name": name, "hostname": hostname, "ip_address": ip,
				"platform": platform, "api_key": apiKey, "status": status,
				"agent_version": agentVer, "last_heartbeat": lastHb, "metadata": meta,
				"created_at": ca, "updated_at": ua,
			})
		}
	}
	data["servers"] = servers

	// commands
	commands := []map[string]interface{}{}
	rows2, _ := db.Query("SELECT id, server_id, command_text, status, timeout, exit_code, COALESCE(stdout,''), COALESCE(stderr,''), COALESCE(dispatched_at,''), COALESCE(started_at,''), COALESCE(completed_at,''), created_at FROM commands")
	if rows2 != nil {
		defer rows2.Close()
		for rows2.Next() {
			var id, serverID int64
			var cmdText, status string
			var timeout int
			var exitCode sql.NullInt64
			var stdout, stderr, dispatchedAt, startedAt, completedAt, createdAt string
			rows2.Scan(&id, &serverID, &cmdText, &status, &timeout, &exitCode, &stdout, &stderr, &dispatchedAt, &startedAt, &completedAt, &createdAt)
			ec := interface{}(nil)
			if exitCode.Valid {
				ec = exitCode.Int64
			}
			commands = append(commands, map[string]interface{}{
				"id": id, "server_id": serverID, "command_text": cmdText,
				"status": status, "timeout": timeout, "exit_code": ec,
				"stdout": stdout, "stderr": stderr,
				"dispatched_at": dispatchedAt, "started_at": startedAt,
				"completed_at": completedAt, "created_at": createdAt,
			})
		}
	}
	data["commands"] = commands

	// settings
	settings := map[string]string{}
	rows3, _ := db.Query("SELECT key, value FROM settings")
	if rows3 != nil {
		defer rows3.Close()
		for rows3.Next() {
			var k, v string
			rows3.Scan(&k, &v)
			settings[k] = v
		}
	}
	data["settings"] = settings

	backup := BackupData{
		Version:    "1.0",
		ExportedAt: time.Now().Format(time.RFC3339),
		Data:       data,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=probe-backup-"+time.Now().Format("20060102-150405")+".json")
	json.NewEncoder(w).Encode(backup)
}

func ImportBackup(w http.ResponseWriter, r *http.Request) {
	var backup BackupData
	if err := json.NewDecoder(r.Body).Decode(&backup); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid backup file"})
		return
	}

	db := database.Get()
	tx, err := db.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "transaction failed"})
		return
	}
	defer tx.Rollback()

	serverCount := 0
	if servers, ok := backup.Data["servers"].([]interface{}); ok {
		tx.Exec("DELETE FROM commands")
		tx.Exec("DELETE FROM servers")
		for _, s := range servers {
			sm := s.(map[string]interface{})
			apiKey := sm["api_key"].(string)
			if apiKey == "" {
				apiKey = "sk-restored-" + randomHex(16)
			}
			tx.Exec(`INSERT INTO servers (id, name, hostname, ip_address, platform, api_key, status, agent_version, last_heartbeat, metadata, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				sm["id"], sm["name"], sm["hostname"], sm["ip_address"], sm["platform"],
				apiKey, sm["status"], sm["agent_version"], sm["last_heartbeat"],
				sm["metadata"], sm["created_at"], sm["updated_at"])
			serverCount++
		}
	}

	cmdCount := 0
	if commands, ok := backup.Data["commands"].([]interface{}); ok {
		for _, c := range commands {
			cm := c.(map[string]interface{})
			tx.Exec(`INSERT INTO commands (id, server_id, command_text, status, timeout, exit_code, stdout, stderr, dispatched_at, started_at, completed_at, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				cm["id"], cm["server_id"], cm["command_text"], cm["status"], cm["timeout"],
				cm["exit_code"], cm["stdout"], cm["stderr"],
				cm["dispatched_at"], cm["started_at"], cm["completed_at"], cm["created_at"])
			cmdCount++
		}
	}

	settingCount := 0
	if settings, ok := backup.Data["settings"].(map[string]interface{}); ok {
		for k, v := range settings {
			tx.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
				ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now')`,
				k, v.(string))
			settingCount++
		}
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "import failed: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "backup imported",
		"servers": serverCount,
		"commands": cmdCount,
		"settings": settingCount,
	})
}

func randomHex(n int) string {
	const letters = "abcdef0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%16]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}
