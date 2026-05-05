package handlers

import (
	"net/http"

	"github.com/poouo/nodepulse/database"
)

func Dashboard(w http.ResponseWriter, r *http.Request) {
	db := database.Get()

	var totalServers, onlineServers, offlineServers int
	db.QueryRow("SELECT COUNT(*) FROM servers").Scan(&totalServers)
	db.QueryRow("SELECT COUNT(*) FROM servers WHERE status = 'online'").Scan(&onlineServers)
	db.QueryRow("SELECT COUNT(*) FROM servers WHERE status = 'offline'").Scan(&offlineServers)

	var totalCommands, pendingCommands, runningCommands, failedCommands int
	db.QueryRow("SELECT COUNT(*) FROM commands").Scan(&totalCommands)
	db.QueryRow("SELECT COUNT(*) FROM commands WHERE status = 'pending'").Scan(&pendingCommands)
	db.QueryRow("SELECT COUNT(*) FROM commands WHERE status = 'running'").Scan(&runningCommands)
	db.QueryRow("SELECT COUNT(*) FROM commands WHERE status = 'failed'").Scan(&failedCommands)

	// recent commands (last 10)
	recentCommands := []map[string]interface{}{}
	rows, err := db.Query(`SELECT c.id, c.server_id, s.name as server_name, c.command_text, c.status,
		c.created_at FROM commands c LEFT JOIN servers s ON c.server_id = s.id
		ORDER BY c.created_at DESC LIMIT 10`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, serverID int64
			var serverName, commandText, status, createdAt string
			rows.Scan(&id, &serverID, &serverName, &commandText, &status, &createdAt)
			recentCommands = append(recentCommands, map[string]interface{}{
				"id":          id,
				"server_id":   serverID,
				"server_name": serverName,
				"command_text": commandText,
				"status":      status,
				"created_at":  createdAt,
			})
		}
	}

	// recent servers (last 5)
	recentServers := []map[string]interface{}{}
	rows2, err := db.Query(`SELECT id, name, hostname, platform, status, last_heartbeat
		FROM servers ORDER BY updated_at DESC LIMIT 5`)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var id int64
			var name, hostname, platform, status, lastHb string
			rows2.Scan(&id, &name, &hostname, &platform, &status, &lastHb)
			recentServers = append(recentServers, map[string]interface{}{
				"id":             id,
				"name":           name,
				"hostname":       hostname,
				"platform":       platform,
				"status":         status,
				"last_heartbeat": lastHb,
			})
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"total_servers":    totalServers,
		"online_servers":   onlineServers,
		"offline_servers":  offlineServers,
		"total_commands":   totalCommands,
		"pending_commands": pendingCommands,
		"running_commands": runningCommands,
		"failed_commands":  failedCommands,
		"recent_commands":  recentCommands,
		"recent_servers":   recentServers,
	})
}
