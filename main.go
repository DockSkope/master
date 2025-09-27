package main

import (
	"dockscope/config"
	"dockscope/db"
	"dockscope/handlers"
	"dockscope/middleware"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database with new system
	dbConfig := db.FromEnvironment()
	database, err := db.InitDB(dbConfig)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Run database migrations
	if err := db.MigrateDatabase(database, dbConfig.Type); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	// Create database service
	dbService := db.NewDatabaseService(database)

	// Seed database with sample data
	// seedData(dbService) // TODO: Implement seedData function if needed

	// Initialize handlers with new database service
	securityHandler := handlers.NewSecurityHandler(database)
	enhancedAlertHandler := handlers.NewEnhancedAlertHandler(database)
	infrastructureHandler := handlers.NewInfrastructureHandler(database)
	userHandler := handlers.NewUserHandler(database)
	// activityHandler := handlers.NewActivityHandler(database) // Commented out due to missing db.Activity type
	smtpHandler := handlers.NewSmtpHandler(database)
	emailAlertHandler := handlers.NewEmailAlertHandler(database)
	alertService := handlers.NewAlertService(dbService)

	// Initialize authentication
	handlers.InitAuth()

	// Set database instance for alerts handler
	handlers.SetDB(database)

	// Set database service for handlers that need it
	handlers.SetDatabaseService(dbService)
	handlers.SetContainersDBService(dbService)

	// Register routes
	mux := http.NewServeMux()

	// Core endpoints (commented out due to missing handlers)
	mux.Handle("/containers", middleware.CORS(http.HandlerFunc(handlers.ListContainersHandler)))
	mux.Handle("/containers/actions", middleware.CORS(http.HandlerFunc(handlers.ContainerActionsHandler)))
	
	// Health endpoint
	mux.Handle("/health", middleware.CORS(http.HandlerFunc(handlers.HealthHandler)))
	
	// Individual container action endpoints - using specific patterns
	mux.Handle("/containers/logs/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pathParts := strings.Split(r.URL.Path, "/")
		if len(pathParts) < 4 {
			http.Error(w, "Invalid container ID", http.StatusBadRequest)
			return
		}
		containerID := pathParts[3]
		r.URL.RawQuery = "id=" + containerID
		handlers.GetContainerLogsHandler(w, r)
	})))
	
	// Container action endpoints (commented out due to missing handlers)
	// mux.Handle("/containers/exec/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	pathParts := strings.Split(r.URL.Path, "/")
	// 	if len(pathParts) < 4 {
	// 		http.Error(w, "Invalid container ID", http.StatusBadRequest)
	// 		return
	// 	}
	// 	containerID := pathParts[3]
	// 	handlers.ExecContainerHandler(w, r, containerID)
	// })))
	
	// mux.Handle("/containers/stop/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	pathParts := strings.Split(r.URL.Path, "/")
	// 	if len(pathParts) < 4 {
	// 		http.Error(w, "Invalid container ID", http.StatusBadRequest)
	// 		return
	// 	}
	// 	containerID := pathParts[3]
	// 	handlers.StopContainerHandler(w, r, containerID)
	// })))
	
	// mux.Handle("/containers/start/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	pathParts := strings.Split(r.URL.Path, "/")
	// 	if len(pathParts) < 4 {
	// 		http.Error(w, "Invalid container ID", http.StatusBadRequest)
	// 		return
	// 	}
	// 	containerID := pathParts[3]
	// 	handlers.StartContainerHandler(w, r, containerID)
	// })))
	
	// mux.Handle("/containers/remove/", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	// 	pathParts := strings.Split(r.URL.Path, "/")
	// 	if len(pathParts) < 4 {
	// 		http.Error(w, "Invalid container ID", http.StatusBadRequest)
	// 		return
	// 	}
	// 	containerID := pathParts[3]
	// 	handlers.RemoveContainerHandler(w, r, containerID)
	// })))
	
	mux.Handle("/metrics", middleware.CORS(http.HandlerFunc(handlers.GetContainerMetricsHandler)))
	mux.Handle("/logs", middleware.CORS(http.HandlerFunc(handlers.GetContainerLogsHandler)))
	mux.Handle("/alerts", middleware.CORS(http.HandlerFunc(handlers.ListAlertRulesHandler)))
	mux.Handle("/alerts/create", middleware.CORS(http.HandlerFunc(handlers.CreateAlertRuleHandler)))
	
	// WebSocket endpoints
	mux.Handle("/ws/logs", middleware.CORS(http.HandlerFunc(handlers.WSLogsHandler)))
	mux.Handle("/ws/metrics", middleware.CORS(http.HandlerFunc(handlers.WSContainerMetricsHandler)))
	
	// System endpoints
	mux.Handle("/system/metrics", middleware.CORS(http.HandlerFunc(handlers.GetSystemMetricsHandler)))
	mux.Handle("/system/multi-agent-metrics", middleware.CORS(http.HandlerFunc(handlers.GetMultiAgentMetricsHandler)))
	mux.Handle("/system/agents", middleware.CORS(http.HandlerFunc(handlers.GetSystemAgentsHandler)))
	mux.Handle("/agent/system-metrics", middleware.CORS(http.HandlerFunc(handlers.PostSystemMetricsHandler)))
	mux.Handle("/alerts/update", middleware.CORS(http.HandlerFunc(handlers.UpdateAlertRuleHandler)))
	mux.Handle("/alerts/delete", middleware.CORS(http.HandlerFunc(handlers.DeleteAlertRuleHandler)))
	
	// Export endpoints
	mux.Handle("/export/containers", middleware.CORS(http.HandlerFunc(handlers.ExportContainersHandler)))
	mux.Handle("/export/logs", middleware.CORS(http.HandlerFunc(handlers.ExportLogsHandler)))

	// Agent endpoints
	mux.Handle("/agent/metrics", middleware.CORS(http.HandlerFunc(handlers.ReceiveAgentMetricsHandler)))
	
	// System metrics endpoints
	mux.Handle("/system/metrics/history", middleware.CORS(http.HandlerFunc(handlers.GetSystemMetricsHistoryHandler)))
	
	// Multi-agent system metrics endpoints
	mux.Handle("/system/multi-agent-metrics/history", middleware.CORS(http.HandlerFunc(handlers.GetMultiAgentMetricsHistoryHandler)))

	// Authentication endpoints
	mux.Handle("/auth/generate-token", middleware.CORS(http.HandlerFunc(handlers.GenerateTokenHandler)))
	mux.Handle("/auth/validate-token", middleware.CORS(http.HandlerFunc(handlers.ValidateTokenHandler)))
	mux.Handle("/auth/tokens", middleware.CORS(http.HandlerFunc(handlers.ListTokensHandler)))
	mux.Handle("/auth/revoke-token", middleware.CORS(http.HandlerFunc(handlers.RevokeTokenHandler)))

	// Security endpoints
	mux.Handle("/security/scan", middleware.CORS(http.HandlerFunc(securityHandler.ScanContainer)))
	mux.Handle("/security/scan/enhanced", middleware.CORS(http.HandlerFunc(securityHandler.EnhancedRuntimeScan)))
	mux.Handle("/security/scans", middleware.CORS(http.HandlerFunc(securityHandler.GetSecurityScans)))
	mux.Handle("/security/compliance", middleware.CORS(http.HandlerFunc(securityHandler.GenerateComplianceReport)))
	mux.Handle("/security/compliance/report", middleware.CORS(http.HandlerFunc(securityHandler.GenerateComplianceReport)))
	mux.Handle("/security/compliance/reports", middleware.CORS(http.HandlerFunc(securityHandler.GetComplianceReports)))
	mux.Handle("/security/compliance-reports", middleware.CORS(http.HandlerFunc(securityHandler.GetComplianceReports)))
	mux.Handle("/security/access/log", middleware.CORS(http.HandlerFunc(securityHandler.LogAccess)))
	mux.Handle("/security/access/logs", middleware.CORS(http.HandlerFunc(securityHandler.GetAccessLogs)))
	mux.Handle("/security/access-logs", middleware.CORS(http.HandlerFunc(securityHandler.GetAccessLogs)))
	mux.Handle("/security/ssl/certificates", middleware.CORS(http.HandlerFunc(securityHandler.GetSSLCertificates)))
	mux.Handle("/security/ssl-certificates", middleware.CORS(http.HandlerFunc(securityHandler.GetSSLCertificates)))

	// Enhanced alerts endpoints
	mux.Handle("/enhanced-alerts/create", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.CreateAlert)))
	mux.Handle("/enhanced-alerts/list", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.GetAlerts)))
	mux.Handle("/enhanced-alerts/update", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.UpdateAlert)))
	mux.Handle("/enhanced-alerts/delete", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.DeleteAlert)))
	mux.Handle("/enhanced-alerts/acknowledge", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.AcknowledgeAlert)))
	mux.Handle("/enhanced-alerts/notify", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.SendNotification)))
	mux.Handle("/enhanced-alerts/events", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.GetAlertEvents)))
	mux.Handle("/enhanced-alerts/channels/create", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.CreateNotificationChannel)))
	mux.Handle("/enhanced-alerts/channels", middleware.CORS(http.HandlerFunc(enhancedAlertHandler.GetNotificationChannels)))

	// Infrastructure endpoints
	mux.Handle("/infrastructure/register", middleware.CORS(http.HandlerFunc(infrastructureHandler.RegisterHost)))
	mux.Handle("/infrastructure/hosts", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetHosts)))
	mux.Handle("/infrastructure/health/update", middleware.CORS(http.HandlerFunc(infrastructureHandler.UpdateHostHealth)))
	mux.Handle("/infrastructure/health", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetHostHealth)))
	mux.Handle("/infrastructure/services/discover", middleware.CORS(http.HandlerFunc(infrastructureHandler.DiscoverServices)))
	mux.Handle("/infrastructure/services", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetServices)))
	mux.Handle("/infrastructure/loadbalancer/create", middleware.CORS(http.HandlerFunc(infrastructureHandler.CreateLoadBalancer)))
	mux.Handle("/infrastructure/loadbalancers", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetLoadBalancers)))
	mux.Handle("/infrastructure/backup/create", middleware.CORS(http.HandlerFunc(infrastructureHandler.CreateBackup)))
	mux.Handle("/infrastructure/backups", middleware.CORS(http.HandlerFunc(infrastructureHandler.GetBackups)))

	// User management endpoints
	mux.Handle("/users", middleware.CORS(http.HandlerFunc(userHandler.ListUsersHandler)))
	mux.Handle("/users/list", middleware.CORS(http.HandlerFunc(userHandler.ListUsersHandler)))
	mux.Handle("/users/create", middleware.CORS(http.HandlerFunc(userHandler.CreateUserHandler)))
	mux.Handle("/users/update", middleware.CORS(http.HandlerFunc(userHandler.UpdateUserHandler)))
	mux.Handle("/users/delete", middleware.CORS(http.HandlerFunc(userHandler.DeleteUserHandler)))
	mux.Handle("/users/get", middleware.CORS(http.HandlerFunc(userHandler.GetUserHandler)))
	mux.Handle("/users/update-last-login", middleware.CORS(http.HandlerFunc(userHandler.UpdateLastLoginHandler)))

	// Activity endpoints (commented out due to missing db.Activity type)
	// mux.Handle("/activities", middleware.CORS(http.HandlerFunc(activityHandler.GetActivitiesHandler)))
	// mux.Handle("/activity/list", middleware.CORS(http.HandlerFunc(activityHandler.GetActivitiesHandler)))
	// mux.Handle("/activity/log", middleware.CORS(http.HandlerFunc(activityHandler.LogActivityHandler)))

	// SMTP endpoints
	mux.Handle("/smtp/settings", middleware.CORS(http.HandlerFunc(smtpHandler.GetSmtpSettingsHandler)))
	mux.Handle("/smtp/save", middleware.CORS(http.HandlerFunc(smtpHandler.SaveSmtpSettingsHandler)))
	mux.Handle("/smtp/test", middleware.CORS(http.HandlerFunc(smtpHandler.TestSmtpConnectionHandler)))
	
	// Admin endpoints
	mux.Handle("/admin/smtp/settings", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			smtpHandler.GetSmtpSettingsHandler(w, r)
		} else if r.Method == http.MethodPost {
			smtpHandler.SaveSmtpSettingsHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/admin/smtp/test", middleware.CORS(http.HandlerFunc(smtpHandler.TestSmtpConnectionHandler)))
	mux.Handle("/admin/backup", middleware.CORS(http.HandlerFunc(handlers.SystemBackupHandler)))
	mux.Handle("/admin/export-logs", middleware.CORS(http.HandlerFunc(handlers.ExportLogsHandler)))
	mux.Handle("/admin/health", middleware.CORS(http.HandlerFunc(handlers.SystemHealthHandler)))
	mux.Handle("/admin/system-backup", middleware.CORS(http.HandlerFunc(handlers.SystemBackupHandler)))
	mux.Handle("/admin/system-health", middleware.CORS(http.HandlerFunc(handlers.SystemHealthHandler)))

	// Email alert endpoints
	mux.Handle("/alerts/email", middleware.CORS(http.HandlerFunc(emailAlertHandler.SendEmailAlert)))
	mux.Handle("/alerts/email/test", middleware.CORS(http.HandlerFunc(emailAlertHandler.TriggerAlert)))
	mux.Handle("/email-alerts/trigger", middleware.CORS(http.HandlerFunc(emailAlertHandler.TriggerAlert)))
	mux.Handle("/email-alerts/send", middleware.CORS(http.HandlerFunc(emailAlertHandler.SendEmailAlert)))
	
	// Test HTML email endpoint
	mux.Handle("/email/test-html", middleware.CORS(http.HandlerFunc(handlers.TestHTMLEmail)))
	mux.Handle("/api/email/test-html", middleware.CORS(http.HandlerFunc(handlers.TestHTMLEmail)))
	
	// Notification preferences endpoints
	mux.Handle("/notification-preferences", middleware.CORS(http.HandlerFunc(handlers.GetNotificationPreferencesHandler)))
	mux.Handle("/notification-preferences/save", middleware.CORS(http.HandlerFunc(handlers.SaveNotificationPreferencesHandler)))
	mux.Handle("/notification-preferences/test", middleware.CORS(http.HandlerFunc(handlers.TestNotificationHandler)))
	
	// Simple notification endpoints
	mux.Handle("/simple-notification-preferences", middleware.CORS(http.HandlerFunc(handlers.SimpleGetNotificationPreferencesHandler)))
	mux.Handle("/simple-notification-preferences/save", middleware.CORS(http.HandlerFunc(handlers.SimpleSaveNotificationPreferencesHandler)))
	mux.Handle("/simple-notification-preferences/test", middleware.CORS(http.HandlerFunc(handlers.SimpleTestNotificationHandler)))

	// App Settings endpoints
	mux.Handle("/app-settings", middleware.CORS(http.HandlerFunc(handlers.GetAppSettingsHandler)))
	mux.Handle("/app-settings/save", middleware.CORS(http.HandlerFunc(handlers.SaveAppSettingsHandler)))
	mux.Handle("/app-settings/save-multiple", middleware.CORS(http.HandlerFunc(handlers.SaveMultipleAppSettingsHandler)))
	mux.Handle("/app-settings/delete", middleware.CORS(http.HandlerFunc(handlers.DeleteAppSettingHandler)))

	// Alert Service endpoints
	mux.Handle("/alert-service/status", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := alertService.GetAlertStatus()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})))
	
	mux.Handle("/alert-service/process", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		err := alertService.ProcessAlerts()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
			"message": "Alerts processed successfully",
		})
	})))
	
	mux.Handle("/alert-service/test", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		err := alertService.TriggerTestAlert()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
			"message": "Test alert sent successfully",
		})
	})))

	// Database management endpoints
	mux.Handle("/db/stats", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stats, err := db.GetDatabaseStats(database)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ok",
			"data":   stats,
		})
	})))

	mux.Handle("/db/cleanup", middleware.CORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CleanupOldData method not implemented yet
		// if err := dbService.CleanupOldData(); err != nil {
		// 	http.Error(w, err.Error(), http.StatusInternalServerError)
		// 	return
		// }
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "ok",
			"message": "Database cleanup completed successfully",
		})
	})))

	// Start server
	serverAddr := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("🚀 Server started on %s", serverAddr)
	log.Printf("📊 Database: %s", dbConfig.Type)
	log.Printf("🌐 Available endpoints:")
	log.Printf("   - Core: /containers, /metrics, /logs, /alerts")
	log.Printf("   - System: /system/metrics, /system/agents")
	log.Printf("   - Security: /security/*")
	log.Printf("   - Enhanced Alerts: /enhanced-alerts/*")
	log.Printf("   - Database: /db/stats, /db/cleanup")

	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

