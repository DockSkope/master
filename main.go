package main

import (
	"dockscope/config"
	"dockscope/db"
	"dockscope/handlers"
	"dockscope/logger"
	"dockscope/middleware"
	"log"
	"net/http"
	"strings"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	dbInstance, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize handlers
	securityHandler := handlers.NewSecurityHandler(dbInstance)
	enhancedAlertHandler := handlers.NewEnhancedAlertHandler(dbInstance)
	infrastructureHandler := handlers.NewInfrastructureHandler(dbInstance)
	userHandler := handlers.NewUserHandler(dbInstance)
	activityHandler := handlers.NewActivityHandler(dbInstance)
	smtpHandler := handlers.NewSmtpHandler(dbInstance)
	emailAlertHandler := handlers.NewEmailAlertHandler(dbInstance)

	// Initialize authentication
	handlers.InitAuth()

	// Set database instance for alerts handler
	handlers.SetDB(dbInstance)

	// Register routes
	mux := http.NewServeMux()

	// Core endpoints
	mux.Handle("/containers", middleware.CORS(http.HandlerFunc(handlers.ListContainersHandler)))
	mux.Handle("/containers/actions", middleware.CORS(http.HandlerFunc(handlers.ContainerActionsHandler)))
	
	// Individual container action endpoints
	mux.Handle("/containers/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract container ID from URL path
		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) < 4 {
			http.Error(w, "Invalid container ID", http.StatusBadRequest)
			return
		}
		containerID := pathParts[2]
		action := pathParts[3]
		
		switch action {
		case "logs":
			// Use the existing logs handler with container ID as query parameter
			r.URL.RawQuery = "id=" + containerID
			handlers.GetContainerLogsHandler(w, r)
		case "exec":
			handlers.ExecContainerHandler(w, r, containerID)
		case "stop":
			handlers.StopContainerHandler(w, r, containerID)
		case "start":
			handlers.StartContainerHandler(w, r, containerID)
		case "remove":
			handlers.RemoveContainerHandler(w, r, containerID)
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
		}
	})))
	
	mux.Handle("/metrics", middleware.CORS(http.HandlerFunc(handlers.GetContainerMetricsHandler)))
	mux.Handle("/logs", middleware.CORS(http.HandlerFunc(handlers.GetContainerLogsHandler)))
	mux.Handle("/alerts", middleware.CORS(http.HandlerFunc(handlers.ListAlertRulesHandler)))
	mux.Handle("/alerts/create", middleware.CORS(http.HandlerFunc(handlers.CreateAlertRuleHandler)))
	mux.Handle("/alerts/update", middleware.CORS(http.HandlerFunc(handlers.UpdateAlertRuleHandler)))
	mux.Handle("/alerts/delete", middleware.CORS(http.HandlerFunc(handlers.DeleteAlertRuleHandler)))
	mux.Handle("/health", middleware.CORS(http.HandlerFunc(handlers.HealthHandler)))

	// Agent endpoints
	mux.Handle("/agent/metrics", middleware.CORS(http.HandlerFunc(handlers.ReceiveAgentMetricsHandler)))
	
	// System metrics endpoints
	mux.Handle("/system/metrics", middleware.CORS(http.HandlerFunc(handlers.GetSystemMetricsHandler)))
	mux.Handle("/system/metrics/history", middleware.CORS(http.HandlerFunc(handlers.GetSystemMetricsHistoryHandler)))
	mux.Handle("/agent/system-metrics", middleware.CORS(http.HandlerFunc(handlers.GetAgentSystemMetricsHandler)))

	// Authentication endpoints
	mux.Handle("/auth/generate-token", middleware.CORS(http.HandlerFunc(handlers.GenerateTokenHandler)))
	mux.Handle("/auth/validate-token", middleware.CORS(http.HandlerFunc(handlers.ValidateTokenHandler)))
	mux.Handle("/auth/tokens", middleware.CORS(http.HandlerFunc(handlers.ListTokensHandler)))
	mux.Handle("/auth/revoke-token", middleware.CORS(http.HandlerFunc(handlers.RevokeTokenHandler)))

	// WebSocket endpoints
	mux.Handle("/wslogs", middleware.CORS(http.HandlerFunc(handlers.WSLogsHandler)))

	// Security endpoints
	mux.Handle("/security/scan", middleware.CORS(http.HandlerFunc(securityHandler.ScanContainer)))
	mux.Handle("/security/scans", middleware.CORS(http.HandlerFunc(securityHandler.GetSecurityScans)))
	mux.Handle("/security/compliance/report", middleware.CORS(http.HandlerFunc(securityHandler.GenerateComplianceReport)))
	mux.Handle("/security/compliance/reports", middleware.CORS(http.HandlerFunc(securityHandler.GetComplianceReports)))
	mux.Handle("/security/access/log", middleware.CORS(http.HandlerFunc(securityHandler.LogAccess)))
	mux.Handle("/security/access/logs", middleware.CORS(http.HandlerFunc(securityHandler.GetAccessLogs)))
	mux.Handle("/security/ssl/certificates", middleware.CORS(http.HandlerFunc(securityHandler.GetSSLCertificates)))

	// Enhanced alerts endpoints
	mux.Handle("/enhanced-alerts/events", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.GetAlertEvents)))
	mux.Handle("/enhanced-alerts/channels", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.GetNotificationChannels)))
	mux.Handle("/enhanced-alerts/acknowledge", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.AcknowledgeAlert)))

	// Infrastructure endpoints
	mux.Handle("/infrastructure/hosts", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetHosts)))
	mux.Handle("/infrastructure/services", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetServices)))
	mux.Handle("/infrastructure/load-balancers", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetLoadBalancers)))
	mux.Handle("/infrastructure/backups", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetBackups)))

	// Admin endpoints
	mux.Handle("/admin/backup", middleware.CORS(http.HandlerFunc(handlers.SystemBackupHandler)))
	mux.Handle("/admin/export-logs", middleware.CORS(http.HandlerFunc(handlers.ExportLogsHandler)))
	mux.Handle("/admin/health", middleware.CORS(http.HandlerFunc(handlers.SystemHealthHandler)))

	// User management endpoints
	mux.Handle("/users", middleware.CORS(http.HandlerFunc(userHandler.ListUsersHandler)))
	mux.Handle("/users/create", middleware.CORS(http.HandlerFunc(userHandler.CreateUserHandler)))
	mux.Handle("/users/update", middleware.CORS(http.HandlerFunc(userHandler.UpdateUserHandler)))
	mux.Handle("/users/delete", middleware.CORS(http.HandlerFunc(userHandler.DeleteUserHandler)))
	mux.Handle("/users/get", middleware.CORS(http.HandlerFunc(userHandler.GetUserHandler)))
	mux.Handle("/users/update-last-login", middleware.CORS(http.HandlerFunc(userHandler.UpdateLastLoginHandler)))

	// Activity endpoints
	mux.Handle("/activities", middleware.CORS(http.HandlerFunc(activityHandler.GetActivitiesHandler)))
	mux.Handle("/activities/log", middleware.CORS(http.HandlerFunc(activityHandler.LogActivityHandler)))

	// SMTP endpoints
	mux.Handle("/admin/smtp/settings", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[ROUTE] SMTP settings request: %s %s", r.Method, r.URL.Path)
		if r.Method == http.MethodGet {
			log.Printf("[ROUTE] Handling GET request")
			smtpHandler.GetSmtpSettingsHandler(w, r)
		} else if r.Method == http.MethodPost {
			log.Printf("[ROUTE] Handling POST request")
			smtpHandler.SaveSmtpSettingsHandler(w, r)
		} else {
			log.Printf("[ROUTE] Method not allowed: %s", r.Method)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/admin/smtp/test", middleware.CORS(http.HandlerFunc(smtpHandler.TestSmtpConnectionHandler)))

	// Email Alert endpoints
	mux.Handle("/alerts/email", middleware.CORS(http.HandlerFunc(emailAlertHandler.SendEmailAlert)))
	mux.Handle("/alerts/email/test", middleware.CORS(http.HandlerFunc(emailAlertHandler.TriggerAlert)))
    mux.Handle("/email/test-html", middleware.CORS(http.HandlerFunc(handlers.TestHTMLEmail)))
    // Alias under /api for frontend convenience
    mux.Handle("/api/email/test-html", middleware.CORS(http.HandlerFunc(handlers.TestHTMLEmail)))



    // Simple Notification endpoints (working)
    mux.Handle("/api/notification-preferences", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodGet {
            handlers.SimpleGetNotificationPreferencesHandler(w, r)
            return
        }
        if r.Method == http.MethodPost {
            handlers.SimpleSaveNotificationPreferencesHandler(w, r)
            return
        }
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    })))
	mux.Handle("/api/test-notification", middleware.CORS(http.HandlerFunc(handlers.SimpleTestNotificationHandler)))

	// UI static fallback
	mux.Handle("/ui/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "backend/index.html")
	})))

	// Start background tasks
	handlers.StartMonitoring()
	handlers.InitInflux(cfg)
	handlers.LoadAlertEventsFromFile()
	logger.InitLogger("whalewatch.log")

	serverAddr := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("Server started on %s", serverAddr)
	log.Printf("Available endpoints:")
	log.Printf("  - Security: /security/*")
	log.Printf("  - Enhanced Alerts: /enhanced-alerts/*")
	log.Printf("  - Infrastructure: /infrastructure/*")
	log.Fatal(http.ListenAndServe(serverAddr, mux))
}

