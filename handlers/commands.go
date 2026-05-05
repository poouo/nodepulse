package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/poouo/nodepulse/database"
)

type CommandJSON struct {
	ID           int64  `json:"id"`
	ServerID     int64  `json:"server_id"`
	CommandText  string `json:"command_text"`
	Status       string `json:"status"`
	Timeout      int    `json:"timeout"`
	ExitCode     *int   `json:"exit_code"`
	Stdout       string `json:"stdout,omitempty"`
	Stderr       string `json:"stderr,omitempty"`
	DispatchedAt string `json:"dispatched_at,omitempty"`
	StartedAt    string `json:"started_at,omitempty"`
	CompletedAt  string `json:"completed_at,omitempty"`
	CreatedAt    string `json:"created_at"`
}

func ListCommands(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	serverID := q.Get("server_id")
	status := q.Get("status")
	limit := q.Get("limit")
	offset := q.Get("offset")

	if limit == "" {
		limit = "50"
	}
	if offset == "" {
		offset = "0"
	}

	query := `SELECT id, server_id, command_text, status, timeout, exit_code,
		COALESCE(stdout,''), COALESCE(stderr,''),
		COALESCE(dispatched_at,''), COALESCE(started_at,''), COALESCE(completed_at,''), created_at
		FROM commands WHERE 1=1`
	args := []interface{}{}

	if serverID != "" {
		query += " AND server_id = ?"
		args = append(args, serverID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	db := database.Get()
	rows, err := db.Query(query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	defer rows.Close()

	commands := []CommandJSON{}
	for rows.Next() {
		var c CommandJSON
		rows.Scan(&c.ID, &c.ServerID, &c.CommandText, &c.Status, &c.Timeout,
			&c.ExitCode, &c.Stdout, &c.Stderr,
			&c.DispatchedAt, &c.StartedAt, &c.CompletedAt, &c.CreatedAt)
		commands = append(commands, c)
	}

	// total count
	var total int
	countQuery := "SELECT COUNT(*) FROM commands WHERE 1=1"
	countArgs := []interface{}{}
	if serverID != "" {
		countQuery += " AND server_id = ?"
		countArgs = append(countArgs, serverID)
	}
	if status != "" {
		countQuery += " AND status = ?"
		countArgs = append(countArgs, status)
	}
	db.QueryRow(countQuery, countArgs...).Scan(&total)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"commands": commands,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

func GetCommand(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	db := database.Get()
	var c CommandJSON
	err := db.QueryRow(`SELECT id, server_id, command_text, status, timeout, exit_code,
		COALESCE(stdout,''), COALESCE(stderr,''),
		COALESCE(dispatched_at,''), COALESCE(started_at,''), COALESCE(completed_at,''), created_at
		FROM commands WHERE id = ?`, id).
		Scan(&c.ID, &c.ServerID, &c.CommandText, &c.Status, &c.Timeout,
			&c.ExitCode, &c.Stdout, &c.Stderr,
			&c.DispatchedAt, &c.StartedAt, &c.CompletedAt, &c.CreatedAt)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "command not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"command": c})
}

type dispatchRequest struct {
	ServerID    int64  `json:"server_id"`
	CommandText string `json:"command_text"`
	Timeout     int    `json:"timeout"`
}

func DispatchCommand(w http.ResponseWriter, r *http.Request) {
	var req dispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.ServerID == 0 || req.CommandText == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "server_id and command_text required"})
		return
	}
	if req.Timeout == 0 {
		req.Timeout = 30
	}

	db := database.Get()
	// verify server exists
	var exists bool
	db.QueryRow("SELECT 1 FROM servers WHERE id = ?", req.ServerID).Scan(&exists)
	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "server not found"})
		return
	}

	result, err := db.Exec(`INSERT INTO commands (server_id, command_text, timeout, dispatched_at)
		VALUES (?, ?, ?, datetime('now'))`, req.ServerID, req.CommandText, req.Timeout)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "dispatch failed"})
		return
	}
	id, _ := result.LastInsertId()

	var c CommandJSON
	db.QueryRow(`SELECT id, server_id, command_text, status, timeout, exit_code,
		COALESCE(stdout,''), COALESCE(stderr,''),
		COALESCE(dispatched_at,''), COALESCE(started_at,''), COALESCE(completed_at,''), created_at
		FROM commands WHERE id = ?`, id).
		Scan(&c.ID, &c.ServerID, &c.CommandText, &c.Status, &c.Timeout,
			&c.ExitCode, &c.Stdout, &c.Stderr,
			&c.DispatchedAt, &c.StartedAt, &c.CompletedAt, &c.CreatedAt)

	writeJSON(w, http.StatusCreated, map[string]interface{}{"command": c})
}

func DeleteCommand(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	db := database.Get()
	_, err := db.Exec("DELETE FROM commands WHERE id = ?", id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "delete failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
}
