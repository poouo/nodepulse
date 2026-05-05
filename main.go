package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/poouo/nodepulse/config"
	"github.com/poouo/nodepulse/database"
	"github.com/poouo/nodepulse/handlers"
	"github.com/poouo/nodepulse/middleware"

	"golang.org/x/crypto/bcrypt"
)

//go:embed static/*
var staticFiles embed.FS

//go:embed agent/scripts/*
var agentScripts embed.FS

func main() {
	// Find settings.yaml - try multiple paths
	configPath := "settings.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = filepath.Join("..", "settings.yaml")
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if exe, err := os.Executable(); err == nil {
			base := filepath.Dir(exe)
			configPath = filepath.Join(base, "settings.yaml")
		}
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(cfg.Database.Path), 0755); err != nil {
		log.Fatalf("Failed to create data dir: %v", err)
	}

	// Initialize database
	if err := database.Init(cfg.Database.Path); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	defer database.Close()

	// Load embedded agent scripts
	loadAgentScripts()

	// Seed default data
	seedData(cfg)

	// Set JWT globals in handlers
	handlers.JWTSecret = cfg.Auth.JWTSecret
	handlers.JWTExpiryHours = cfg.Auth.JWTExpiryHours

	// Create router
	mux := http.NewServeMux()

	// Auth routes (public, with rate limiting on login)
	mux.Handle("POST /api/auth/login", middleware.RateLimitLogin(http.HandlerFunc(handlers.AuthLogin)))

	// Protected web routes
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/auth/me", handlers.AuthMe)
	protected.HandleFunc("POST /api/auth/change-password", handlers.AuthChangePassword)

	protected.HandleFunc("GET /api/servers", handlers.ListServers)
	protected.HandleFunc("GET /api/servers/{id}", handlers.GetServer)
	protected.HandleFunc("POST /api/servers", handlers.CreateServer)
	protected.HandleFunc("PUT /api/servers/{id}", handlers.UpdateServer)
	protected.HandleFunc("DELETE /api/servers/{id}", handlers.DeleteServer)
	protected.HandleFunc("POST /api/servers/{id}/rotate-key", handlers.RotateServerKey)

	protected.HandleFunc("GET /api/commands", handlers.ListCommands)
	protected.HandleFunc("GET /api/commands/{id}", handlers.GetCommand)
	protected.HandleFunc("POST /api/commands", handlers.DispatchCommand)
	protected.HandleFunc("DELETE /api/commands/{id}", handlers.DeleteCommand)

	protected.HandleFunc("GET /api/dashboard", handlers.Dashboard)

	protected.HandleFunc("GET /api/settings", handlers.GetSettings)
	protected.HandleFunc("PUT /api/settings", handlers.UpdateSettings)

	protected.HandleFunc("GET /api/backup/export", handlers.ExportBackup)
	protected.HandleFunc("POST /api/backup/import", handlers.ImportBackup)

	mux.Handle("/api/", middleware.RequireJWT(cfg.Auth.JWTSecret)(protected))

	// Agent routes (API key auth, encrypted communication)
	agentMux := http.NewServeMux()
	agentMux.HandleFunc("POST /api/agent/register", handlers.AgentRegister)
	agentMux.HandleFunc("POST /api/agent/heartbeat", handlers.AgentHeartbeat)
	agentMux.HandleFunc("GET /api/agent/poll", handlers.AgentPoll)
	agentMux.HandleFunc("POST /api/agent/command/{id}/start", handlers.AgentCommandStart)
	agentMux.HandleFunc("POST /api/agent/command/{id}/output", handlers.AgentCommandOutput)
	agentMux.HandleFunc("POST /api/agent/command/{id}/complete", handlers.AgentCommandComplete)

	mux.Handle("/api/agent/", middleware.RequireAPIKey(agentMux))

	// Install/uninstall scripts (public, template from query params)
	mux.HandleFunc("GET /api/agent/install.sh", handlers.AgentInstallScript)
	mux.HandleFunc("GET /api/agent/install.ps1", handlers.AgentInstallPs1)
	mux.HandleFunc("GET /api/agent/uninstall.sh", handlers.AgentUninstallScript)
	mux.HandleFunc("GET /api/agent/uninstall.ps1", handlers.AgentUninstallPs1)

	// Agent binary downloads - serve from agents directory
	mux.HandleFunc("GET /api/agent/binary/linux-amd64", func(w http.ResponseWriter, r *http.Request) {
		serveAgentBinary(w, "nodepulse-agent-linux-amd64")
	})
	mux.HandleFunc("GET /api/agent/binary/windows-amd64", func(w http.ResponseWriter, r *http.Request) {
		serveAgentBinary(w, "nodepulse-agent-windows-amd64.exe")
	})

	// Static files (embedded)
	staticFS, _ := fs.Sub(staticFiles, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// SPA - serve HTML for non-API routes (no method prefix to avoid conflict with /api/)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" || r.URL.Path == "/login.html" {
			data, _ := staticFiles.ReadFile("static/login.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(data)
			return
		}
		data, _ := staticFiles.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	handler := corsWrapper(mux)

	addr := "0.0.0.0:5000"
	log.Printf("NodePulse starting on %s", addr)
	log.Printf("Database: %s", cfg.Database.Path)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func corsWrapper(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loadAgentScripts() {
	handlers.Scripts = make(map[string]string)
	entries, err := agentScripts.ReadDir("agent/scripts")
	if err != nil {
		log.Printf("Warning: cannot read agent scripts: %v", err)
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		data, err := agentScripts.ReadFile("agent/scripts/" + entry.Name())
		if err != nil {
			log.Printf("Warning: cannot read script %s: %v", entry.Name(), err)
			continue
		}
		handlers.Scripts[entry.Name()] = strings.ReplaceAll(string(data), "\r\n", "\n")
	}
	log.Printf("Loaded %d agent scripts", len(handlers.Scripts))
}

func seedData(cfg *config.Config) {
	db := database.Get()

	// Seed default admin user
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count == 0 {
		// Hash with SHA-256 first (client does this), then bcrypt
		clientHash := sha256Hex(cfg.Auth.AdminPassword)
		hash, err := bcrypt.GenerateFromPassword([]byte(clientHash), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}
		db.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)",
			cfg.Auth.AdminUsername, string(hash))
		log.Printf("Created default admin user: %s", cfg.Auth.AdminUsername)
	}

	// Seed default settings
	defaultSettings := map[string]string{
		"app_title":                 cfg.App.Title,
		"jwt_expiry_hours":          "24",
		"agent_poll_interval":       "2",
		"agent_heartbeat_interval":  "30",
		"agent_default_timeout":     "30",
		"agent_offline_threshold":   "90",
	}
	for k, v := range defaultSettings {
		db.Exec(`INSERT OR IGNORE INTO settings (key, value) VALUES (?, ?)`, k, v)
	}

	// Mark offline servers that haven't heartbeat
	db.Exec(`UPDATE servers SET status = 'offline'
		WHERE status = 'online'
		AND last_heartbeat < datetime('now', '-90 seconds')`)
}

func sha256Hex(input string) string {
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

func serveAgentBinary(w http.ResponseWriter, filename string) {
	paths := []string{
		filepath.Join("agents", filename),
		filepath.Join("..", "agents", filename),
		filename,
	}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", "attachment; filename="+filename)
			w.Write(data)
			return
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte("agent binary not found\n"))
}
