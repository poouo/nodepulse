package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/poouo/nodepulse/database"
)

func GetSettings(w http.ResponseWriter, r *http.Request) {
	db := database.Get()
	rows, err := db.Query("SELECT key, value FROM settings ORDER BY key")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	defer rows.Close()

	settings := map[string]string{}
	for rows.Next() {
		var k, v string
		rows.Scan(&k, &v)
		settings[k] = v
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"settings": settings})
}

func UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	db := database.Get()
	for k, v := range req {
		_, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now')`, k, v)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "update failed for " + k})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "settings updated"})
}
