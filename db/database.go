package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/lib/pq"           // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type     string // "sqlite" or "postgres"
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
	FilePath string // For SQLite
}

// DefaultConfig returns default database configuration
func DefaultConfig() *DatabaseConfig {
	return &DatabaseConfig{
		Type:     "sqlite", // Default to SQLite
		FilePath: "./data/dockscope.db",
	}
}

// FromEnvironment loads configuration from environment variables
func FromEnvironment() *DatabaseConfig {
	config := DefaultConfig()
	
	if dbType := os.Getenv("DB_TYPE"); dbType != "" {
		config.Type = dbType
	}
	
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		config.Host = dbHost
	}
	
	if dbPort := os.Getenv("DB_PORT"); dbPort != "" {
		if port, err := fmt.Sscanf(dbPort, "%d", &config.Port); err != nil {
			log.Printf("Invalid DB_PORT: %s, using default", dbPort)
		} else {
			config.Port = port
		}
	}
	
	if dbUser := os.Getenv("DB_USER"); dbUser != "" {
		config.User = dbUser
	}
	
	if dbPassword := os.Getenv("DB_PASSWORD"); dbPassword != "" {
		config.Password = dbPassword
	}
	
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		config.Database = dbName
	}
	
	if dbSSLMode := os.Getenv("DB_SSLMODE"); dbSSLMode != "" {
		config.SSLMode = dbSSLMode
	}
	
	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		config.FilePath = dbPath
	}
	
	return config
}

// InitDB initializes the database with the given configuration
func InitDB(config *DatabaseConfig) (*sql.DB, error) {
	if config == nil {
		config = DefaultConfig()
	}
	
	var db *sql.DB
	var err error
	
	switch strings.ToLower(config.Type) {
	case "sqlite":
		db, err = initSQLite(config)
	case "postgres", "postgresql":
		db, err = initPostgreSQL(config)
	default:
		return nil, fmt.Errorf("unsupported database type: %s", config.Type)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %v", err)
	}
	
	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}
	
	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	
	log.Printf("✅ Database initialized successfully (%s)", config.Type)
	
	return db, nil
}

// initSQLite initializes SQLite database
func initSQLite(config *DatabaseConfig) (*sql.DB, error) {
	// Ensure data directory exists
	dataDir := filepath.Dir(config.FilePath)
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %v", err)
	}
	
	// Open SQLite database
	db, err := sql.Open("sqlite3", config.FilePath)
	if err != nil {
		return nil, err
	}
	
	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %v", err)
	}
	
	// Enable WAL mode for better concurrency
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		log.Printf("Warning: failed to enable WAL mode: %v", err)
	}
	
	// Set busy timeout
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		log.Printf("Warning: failed to set busy timeout: %v", err)
	}
	
	return db, nil
}

// initPostgreSQL initializes PostgreSQL database
func initPostgreSQL(config *DatabaseConfig) (*sql.DB, error) {
	// Build connection string
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s",
		config.Host, config.Port, config.User, config.Password, config.Database)
	
	if config.SSLMode != "" {
		connStr += fmt.Sprintf(" sslmode=%s", config.SSLMode)
	}
	
	// Open PostgreSQL database
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	
	return db, nil
}

// MigrateDatabase runs database migrations
func MigrateDatabase(db *sql.DB, dbType string) error {
	log.Println("🔄 Running database migrations...")
	
	// Read schema file
	schemaPath := "./db/schema.sql"
	schemaBytes, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file: %v", err)
	}
	
	schema := string(schemaBytes)
	
	// Adapt schema for PostgreSQL if needed
	if strings.ToLower(dbType) == "postgres" {
		schema = adaptSchemaForPostgreSQL(schema)
	}
	
	// Split schema into individual statements
	statements := splitSQLStatements(schema)
	
	// Execute each statement
	for i, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		
		if _, err := db.Exec(statement); err != nil {
			return fmt.Errorf("failed to execute statement %d: %v\nStatement: %s", i+1, err, statement)
		}
	}
	
	log.Println("✅ Database migrations completed successfully")
	return nil
}

// adaptSchemaForPostgreSQL adapts SQLite schema for PostgreSQL
func adaptSchemaForPostgreSQL(schema string) string {
	// Replace SQLite-specific syntax with PostgreSQL syntax
	replacements := map[string]string{
		"INTEGER PRIMARY KEY AUTOINCREMENT": "SERIAL PRIMARY KEY",
		"BIGSERIAL":                        "BIGSERIAL",
		"INSERT OR IGNORE":                 "INSERT ON CONFLICT DO NOTHING",
		"datetime('now', '+10 years')":     "NOW() + INTERVAL '10 years'",
		"BOOLEAN NOT NULL DEFAULT 1":       "BOOLEAN NOT NULL DEFAULT TRUE",
		"BOOLEAN DEFAULT 0":                "BOOLEAN DEFAULT FALSE",
	}
	
	for old, new := range replacements {
		schema = strings.ReplaceAll(schema, old, new)
	}
	
	return schema
}

// splitSQLStatements splits SQL schema into individual statements
func splitSQLStatements(schema string) []string {
	// Remove comments
	lines := strings.Split(schema, "\n")
	var cleanLines []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		cleanLines = append(cleanLines, line)
	}
	
	// Join lines and split by semicolon
	cleanSchema := strings.Join(cleanLines, " ")
	statements := strings.Split(cleanSchema, ";")
	
	var result []string
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt != "" {
			result = append(result, stmt)
		}
	}
	
	return result
}

// CleanupOldData removes old data to prevent database bloat
func CleanupOldData(db *sql.DB, dbType string) error {
	log.Println("🧹 Cleaning up old data...")
	
	// Define retention periods
	retentionPeriods := map[string]string{
		"container_metrics": "7 days",
		"system_metrics":    "30 days",
		"container_logs":    "7 days",
		"system_logs":       "30 days",
		"audit_logs":        "90 days",
		"alert_events":      "30 days",
	}
	
	for table, retention := range retentionPeriods {
		var deleteQuery string
		
		if strings.ToLower(dbType) == "sqlite" {
			deleteQuery = fmt.Sprintf(
				"DELETE FROM %s WHERE timestamp < datetime('now', '-%s')",
				table, retention)
		} else {
			deleteQuery = fmt.Sprintf(
				"DELETE FROM %s WHERE timestamp < NOW() - INTERVAL '%s'",
				table, retention)
		}
		
		result, err := db.Exec(deleteQuery)
		if err != nil {
			log.Printf("Warning: failed to cleanup %s: %v", table, err)
			continue
		}
		
		if rowsAffected, err := result.RowsAffected(); err == nil {
			log.Printf("Cleaned up %d rows from %s", rowsAffected, table)
		}
	}
	
	log.Println("✅ Data cleanup completed")
	return nil
}

// GetDatabaseStats returns database statistics
func GetDatabaseStats(db *sql.DB) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// Get table row counts
	tables := []string{
		"hosts", "containers", "container_metrics", "system_metrics",
		"container_logs", "system_logs", "alert_rules", "alert_events",
		"audit_logs", "users", "licenses",
	}
	
	for _, table := range tables {
		var count int64
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
		
		if err := db.QueryRow(query).Scan(&count); err != nil {
			log.Printf("Warning: failed to get count for %s: %v", table, err)
			continue
		}
		
		stats[table+"_count"] = count
	}
	
	// Get database size (PostgreSQL only)
	if dbSize, err := getDatabaseSize(db); err == nil {
		stats["database_size_mb"] = dbSize
	}
	
	return stats, nil
}

// getDatabaseSize returns database size in MB
func getDatabaseSize(db *sql.DB) (float64, error) {
	var size float64
	query := `
		SELECT pg_database_size(current_database()) / 1024.0 / 1024.0
	`
	
	err := db.QueryRow(query).Scan(&size)
	return size, err
}

// BackupDatabase creates a backup of the database
func BackupDatabase(config *DatabaseConfig, backupPath string) error {
	switch strings.ToLower(config.Type) {
	case "sqlite":
		return backupSQLite(config.FilePath, backupPath)
	case "postgres", "postgresql":
		return backupPostgreSQL(config, backupPath)
	default:
		return fmt.Errorf("unsupported database type for backup: %s", config.Type)
	}
}

// backupSQLite creates a backup of SQLite database
func backupSQLite(sourcePath, backupPath string) error {
	// Ensure backup directory exists
	backupDir := filepath.Dir(backupPath)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %v", err)
	}
	
	// Copy the database file
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source database: %v", err)
	}
	defer sourceFile.Close()
	
	backupFile, err := os.Create(backupPath)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %v", err)
	}
	defer backupFile.Close()
	
	// Copy file content
	if _, err := backupFile.ReadFrom(sourceFile); err != nil {
		return fmt.Errorf("failed to copy database: %v", err)
	}
	
	log.Printf("✅ SQLite backup created: %s", backupPath)
	return nil
}

// backupPostgreSQL creates a backup of PostgreSQL database
func backupPostgreSQL(config *DatabaseConfig, backupPath string) error {
	// This would use pg_dump command
	// For now, return an error indicating it's not implemented yet
	return fmt.Errorf("PostgreSQL backup not implemented yet")
}

// AlertRule represents an alert rule in the database
type AlertRule struct {
	ID                   int       `json:"id"`
	Name                 string    `json:"name"`
	Description          string    `json:"description"`
	HostID               string    `json:"host_id"`
	ContainerID          string    `json:"container_id"`
	MetricType           string    `json:"metric_type"`
	Condition            string    `json:"condition"`
	Threshold            *float64  `json:"threshold"`
	Operator             string    `json:"operator"`
	Duration             string    `json:"duration"`
	Severity             string    `json:"severity"`
	Enabled              bool      `json:"enabled"`
	NotificationChannels string    `json:"notification_channels"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// DatabaseService provides database operations
type DatabaseService struct {
	db *sql.DB
}

// NewDatabaseService creates a new database service
func NewDatabaseService(db *sql.DB) *DatabaseService {
	return &DatabaseService{db: db}
}

// CreateAlertRule creates a new alert rule
func (s *DatabaseService) CreateAlertRule(rule *AlertRule) error {
	query := `
		INSERT INTO alert_rules (name, description, host_id, container_id, metric_type, condition, threshold, operator, duration, severity, enabled, notification_channels, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	// Handle empty strings as NULL for foreign key fields
	var hostID, containerID interface{}
	if rule.HostID == "" {
		hostID = nil
	} else {
		hostID = rule.HostID
	}
	if rule.ContainerID == "" {
		containerID = nil
	} else {
		containerID = rule.ContainerID
	}
	
	_, err := s.db.Exec(query,
		rule.Name, rule.Description, hostID, containerID,
		rule.MetricType, rule.Condition, rule.Threshold, rule.Operator,
		rule.Duration, rule.Severity, rule.Enabled, rule.NotificationChannels,
		rule.CreatedAt, rule.UpdatedAt)
	
	return err
}

// GetAlertRules returns alert rules with optional filters
func (s *DatabaseService) GetAlertRules(hostID, containerID string) ([]AlertRule, error) {
	query := `SELECT id, name, description, host_id, container_id, metric_type, condition, threshold, operator, duration, severity, enabled, notification_channels, created_at, updated_at FROM alert_rules`
	
	var args []interface{}
	var conditions []string
	
	if hostID != "" {
		conditions = append(conditions, "host_id = ?")
		args = append(args, hostID)
	}
	
	if containerID != "" {
		conditions = append(conditions, "container_id = ?")
		args = append(args, containerID)
	}
	
	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}
	
	query += " ORDER BY created_at DESC"
	
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var rules []AlertRule
	for rows.Next() {
		var rule AlertRule
		var hostID, containerID sql.NullString
		var threshold sql.NullFloat64
		
		err := rows.Scan(
			&rule.ID, &rule.Name, &rule.Description, &hostID, &containerID,
			&rule.MetricType, &rule.Condition, &threshold, &rule.Operator,
			&rule.Duration, &rule.Severity, &rule.Enabled, &rule.NotificationChannels,
			&rule.CreatedAt, &rule.UpdatedAt)
		if err != nil {
			return nil, err
		}
		
		// Handle NULL values
		if hostID.Valid {
			rule.HostID = hostID.String
		} else {
			rule.HostID = ""
		}
		if containerID.Valid {
			rule.ContainerID = containerID.String
		} else {
			rule.ContainerID = ""
		}
		if threshold.Valid {
			rule.Threshold = &threshold.Float64
		} else {
			rule.Threshold = nil
		}
		
		rules = append(rules, rule)
	}
	
	return rules, nil
}

// UpdateAlertRule updates an alert rule
func (s *DatabaseService) UpdateAlertRule(rule *AlertRule) error {
	query := `
		UPDATE alert_rules SET name = ?, description = ?, host_id = ?, container_id = ?, metric_type = ?, condition = ?, threshold = ?, operator = ?, duration = ?, severity = ?, enabled = ?, notification_channels = ?, updated_at = ?
		WHERE id = ?
	`
	
	// Handle empty strings as NULL for foreign key fields
	var hostID, containerID interface{}
	if rule.HostID == "" {
		hostID = nil
	} else {
		hostID = rule.HostID
	}
	if rule.ContainerID == "" {
		containerID = nil
	} else {
		containerID = rule.ContainerID
	}
	
	_, err := s.db.Exec(query,
		rule.Name, rule.Description, hostID, containerID,
		rule.MetricType, rule.Condition, rule.Threshold, rule.Operator,
		rule.Duration, rule.Severity, rule.Enabled, rule.NotificationChannels,
		rule.UpdatedAt, rule.ID)
	
	return err
}

// DeleteAlertRule deletes an alert rule
func (s *DatabaseService) DeleteAlertRule(ruleID int) error {
	query := `DELETE FROM alert_rules WHERE id = ?`
	_, err := s.db.Exec(query, ruleID)
	return err
}

// User represents a user in the database
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	Permissions  string    `json:"permissions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLogin    *time.Time `json:"last_login"`
}

// SmtpSettings represents SMTP configuration
type SmtpSettings struct {
	ID        int       `json:"id"`
	Enabled   bool      `json:"enabled"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	FromEmail string    `json:"from_email"`
	FromName  string    `json:"from_name"`
	UseTLS    bool      `json:"use_tls"`
	UseSSL    bool      `json:"use_ssl"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LoadSmtpSettings loads SMTP settings from database
func (s *DatabaseService) LoadSmtpSettings() (*SmtpSettings, error) {
	query := `SELECT id, enabled, host, port, username, password, from_email, from_name, use_tls, use_ssl, created_at, updated_at FROM smtp_settings WHERE id = 1`
	
	var settings SmtpSettings
	err := s.db.QueryRow(query).Scan(
		&settings.ID, &settings.Enabled, &settings.Host, &settings.Port,
		&settings.Username, &settings.Password, &settings.FromEmail, &settings.FromName,
		&settings.UseTLS, &settings.UseSSL, &settings.CreatedAt, &settings.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			// Return default settings if none exist
			return &SmtpSettings{
				ID:        1,
				Enabled:   false,
				Host:      "localhost",
				Port:      587,
				FromEmail: "alerts@dockscope.local",
				FromName:  "DockScope Alerts",
				UseTLS:    true,
				UseSSL:    false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil
		}
		return nil, err
	}
	
	return &settings, nil
}

// SaveSmtpSettings saves SMTP settings to database
func (s *DatabaseService) SaveSmtpSettings(settings *SmtpSettings) error {
	now := time.Now()
	settings.UpdatedAt = now
	if settings.CreatedAt.IsZero() {
		settings.CreatedAt = now
	}
	
	// First try to update existing record
	updateQuery := `
		UPDATE smtp_settings SET
			enabled = ?, host = ?, port = ?, username = ?, password = ?,
			from_email = ?, from_name = ?, use_tls = ?, use_ssl = ?, updated_at = ?
		WHERE id = ?
	`
	result, err := s.db.Exec(updateQuery,
		settings.Enabled, settings.Host, settings.Port,
		settings.Username, settings.Password, settings.FromEmail, settings.FromName,
		settings.UseTLS, settings.UseSSL, settings.UpdatedAt, settings.ID)
	
	if err != nil {
		return err
	}
	
	// Check if any rows were affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	// If no rows were affected, insert a new record
	if rowsAffected == 0 {
		insertQuery := `
			INSERT INTO smtp_settings (id, enabled, host, port, username, password, from_email, from_name, use_tls, use_ssl, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`
		_, err = s.db.Exec(insertQuery,
			settings.ID, settings.Enabled, settings.Host, settings.Port,
			settings.Username, settings.Password, settings.FromEmail, settings.FromName,
			settings.UseTLS, settings.UseSSL, settings.CreatedAt, settings.UpdatedAt)
	}
	
	return err
}

// LoadUsers loads all users from the database
func (s *DatabaseService) LoadUsers() ([]User, error) {
	query := `SELECT id, username, email, password_hash, role, status, permissions, created_at, updated_at, last_login FROM users ORDER BY created_at DESC`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var users []User
	for rows.Next() {
		var user User
		var lastLogin sql.NullTime
		
		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.PasswordHash,
			&user.Role, &user.Status, &user.Permissions,
			&user.CreatedAt, &user.UpdatedAt, &lastLogin)
		if err != nil {
			return nil, err
		}
		
		if lastLogin.Valid {
			user.LastLogin = &lastLogin.Time
		}
		
		users = append(users, user)
	}
	
	return users, nil
}

// GetUserByEmail gets a user by email
func (s *DatabaseService) GetUserByEmail(email string) (*User, error) {
	query := `SELECT id, username, email, password_hash, role, status, permissions, created_at, updated_at, last_login FROM users WHERE email = ?`
	
	var user User
	var lastLogin sql.NullTime
	
	err := s.db.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Role, &user.Status, &user.Permissions,
		&user.CreatedAt, &user.UpdatedAt, &lastLogin)
	
	if err != nil {
		return nil, err
	}
	
	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}
	
	return &user, nil
}

// SaveUser saves a user to the database
func (s *DatabaseService) SaveUser(user *User) error {
	now := time.Now()
	user.UpdatedAt = now
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	
	query := `
		INSERT INTO users (username, email, password_hash, role, status, permissions, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(email) DO UPDATE SET
			username = excluded.username,
			password_hash = excluded.password_hash,
			role = excluded.role,
			status = excluded.status,
			permissions = excluded.permissions,
			updated_at = excluded.updated_at
	`
	
	_, err := s.db.Exec(query,
		user.Username, user.Email, user.PasswordHash,
		user.Role, user.Status, user.Permissions,
		user.CreatedAt, user.UpdatedAt)
	
	return err
}

// DeleteUser deletes a user from the database
func (s *DatabaseService) DeleteUser(userID int) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := s.db.Exec(query, userID)
	return err
}

// UpdateLastLogin updates the last login time for a user
func (s *DatabaseService) UpdateLastLogin(email string) error {
	query := `UPDATE users SET last_login = ? WHERE email = ?`
	_, err := s.db.Exec(query, time.Now(), email)
	return err
}

// SystemMetrics represents system performance data for database storage
type SystemMetrics struct {
	ID                    int       `json:"id"`
	HostID                string    `json:"host_id"`
	Timestamp             time.Time `json:"timestamp"`
	
	CPUUsagePercent       float64   `json:"cpu_usage_percent"`
	CPUCoreCount          int       `json:"cpu_core_count"`
	CPULoadAverage1m      float64   `json:"cpu_load_average_1m"`
	CPULoadAverage5m      float64   `json:"cpu_load_average_5m"`
	CPULoadAverage15m     float64   `json:"cpu_load_average_15m"`
	
	MemoryTotalBytes      uint64    `json:"memory_total_bytes"`
	MemoryUsedBytes       uint64    `json:"memory_used_bytes"`
	MemoryFreeBytes       uint64    `json:"memory_free_bytes"`
	MemoryUsagePercent    float64   `json:"memory_usage_percent"`
	MemoryAvailableBytes  uint64    `json:"memory_available_bytes"`
	
	DiskTotalBytes        uint64    `json:"disk_total_bytes"`
	DiskUsedBytes         uint64    `json:"disk_used_bytes"`
	DiskFreeBytes         uint64    `json:"disk_free_bytes"`
	DiskUsagePercent      float64   `json:"disk_usage_percent"`
	DiskReadBytes         uint64    `json:"disk_read_bytes"`
	DiskWriteBytes        uint64    `json:"disk_write_bytes"`
	
	NetworkBytesSent      uint64    `json:"network_bytes_sent"`
	NetworkBytesRecv      uint64    `json:"network_bytes_recv"`
	NetworkPacketsSent    uint64    `json:"network_packets_sent"`
	NetworkPacketsRecv    uint64    `json:"network_packets_recv"`
	
	UptimeSeconds         int       `json:"uptime_seconds"`
	ProcessCount          int       `json:"process_count"`
}

// SaveSystemMetrics saves system metrics to the database
func (s *DatabaseService) SaveSystemMetrics(metrics *SystemMetrics) error {
	query := `
		INSERT INTO system_metrics (
			host_id, timestamp,
			cpu_usage_percent, cpu_core_count, cpu_load_average_1m, cpu_load_average_5m, cpu_load_average_15m,
			memory_total_bytes, memory_used_bytes, memory_free_bytes, memory_usage_percent, memory_available_bytes,
			disk_total_bytes, disk_used_bytes, disk_free_bytes, disk_usage_percent, disk_read_bytes, disk_write_bytes,
			network_bytes_sent, network_bytes_recv, network_packets_sent, network_packets_recv,
			uptime_seconds, process_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := s.db.Exec(query,
		metrics.HostID, metrics.Timestamp,
		metrics.CPUUsagePercent, metrics.CPUCoreCount, metrics.CPULoadAverage1m, metrics.CPULoadAverage5m, metrics.CPULoadAverage15m,
		metrics.MemoryTotalBytes, metrics.MemoryUsedBytes, metrics.MemoryFreeBytes, metrics.MemoryUsagePercent, metrics.MemoryAvailableBytes,
		metrics.DiskTotalBytes, metrics.DiskUsedBytes, metrics.DiskFreeBytes, metrics.DiskUsagePercent, metrics.DiskReadBytes, metrics.DiskWriteBytes,
		metrics.NetworkBytesSent, metrics.NetworkBytesRecv, metrics.NetworkPacketsSent, metrics.NetworkPacketsRecv,
		metrics.UptimeSeconds, metrics.ProcessCount)
	
	return err
}

// GetSystemMetrics retrieves system metrics from the database
func (s *DatabaseService) GetSystemMetrics(hostID string, limit int) ([]SystemMetrics, error) {
	query := `
		SELECT id, host_id, timestamp,
			cpu_usage_percent, cpu_core_count, cpu_load_average_1m, cpu_load_average_5m, cpu_load_average_15m,
			memory_total_bytes, memory_used_bytes, memory_free_bytes, memory_usage_percent, memory_available_bytes,
			disk_total_bytes, disk_used_bytes, disk_free_bytes, disk_usage_percent, disk_read_bytes, disk_write_bytes,
			network_bytes_sent, network_bytes_recv, network_packets_sent, network_packets_recv,
			uptime_seconds, process_count
		FROM system_metrics
		WHERE host_id = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`
	
	rows, err := s.db.Query(query, hostID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var metrics []SystemMetrics
	for rows.Next() {
		var m SystemMetrics
		// Use nullable types for fields that might be NULL
		var memoryAvailableBytes sql.NullInt64
		var diskReadBytes sql.NullInt64
		var diskWriteBytes sql.NullInt64
		var uptimeSeconds sql.NullInt64
		var processCount sql.NullInt64
		
		err := rows.Scan(
			&m.ID, &m.HostID, &m.Timestamp,
			&m.CPUUsagePercent, &m.CPUCoreCount, &m.CPULoadAverage1m, &m.CPULoadAverage5m, &m.CPULoadAverage15m,
			&m.MemoryTotalBytes, &m.MemoryUsedBytes, &m.MemoryFreeBytes, &m.MemoryUsagePercent, &memoryAvailableBytes,
			&m.DiskTotalBytes, &m.DiskUsedBytes, &m.DiskFreeBytes, &m.DiskUsagePercent, &diskReadBytes, &diskWriteBytes,
			&m.NetworkBytesSent, &m.NetworkBytesRecv, &m.NetworkPacketsSent, &m.NetworkPacketsRecv,
			&uptimeSeconds, &processCount)
		if err != nil {
			return nil, err
		}
		
		// Handle NULL values
		if memoryAvailableBytes.Valid {
			m.MemoryAvailableBytes = uint64(memoryAvailableBytes.Int64)
		}
		if diskReadBytes.Valid {
			m.DiskReadBytes = uint64(diskReadBytes.Int64)
		}
		if diskWriteBytes.Valid {
			m.DiskWriteBytes = uint64(diskWriteBytes.Int64)
		}
		if uptimeSeconds.Valid {
			m.UptimeSeconds = int(uptimeSeconds.Int64)
		}
		if processCount.Valid {
			m.ProcessCount = int(processCount.Int64)
		}
		
		metrics = append(metrics, m)
	}
	
	return metrics, nil
}

// GetSystemMetricsHistory retrieves system metrics history for a time range
func (s *DatabaseService) GetSystemMetricsHistory(hostID string, startTime, endTime time.Time) ([]SystemMetrics, error) {
	query := `
		SELECT id, host_id, timestamp,
			cpu_usage_percent, cpu_core_count, cpu_load_average_1m, cpu_load_average_5m, cpu_load_average_15m,
			memory_total_bytes, memory_used_bytes, memory_free_bytes, memory_usage_percent, memory_available_bytes,
			disk_total_bytes, disk_used_bytes, disk_free_bytes, disk_usage_percent, disk_read_bytes, disk_write_bytes,
			network_bytes_sent, network_bytes_recv, network_packets_sent, network_packets_recv,
			uptime_seconds, process_count
		FROM system_metrics
		WHERE host_id = ? AND timestamp BETWEEN ? AND ?
		ORDER BY timestamp ASC
	`
	
	rows, err := s.db.Query(query, hostID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var metrics []SystemMetrics
	for rows.Next() {
		var m SystemMetrics
		// Use nullable types for fields that might be NULL
		var memoryAvailableBytes sql.NullInt64
		var diskReadBytes sql.NullInt64
		var diskWriteBytes sql.NullInt64
		var uptimeSeconds sql.NullInt64
		var processCount sql.NullInt64
		
		err := rows.Scan(
			&m.ID, &m.HostID, &m.Timestamp,
			&m.CPUUsagePercent, &m.CPUCoreCount, &m.CPULoadAverage1m, &m.CPULoadAverage5m, &m.CPULoadAverage15m,
			&m.MemoryTotalBytes, &m.MemoryUsedBytes, &m.MemoryFreeBytes, &m.MemoryUsagePercent, &memoryAvailableBytes,
			&m.DiskTotalBytes, &m.DiskUsedBytes, &m.DiskFreeBytes, &m.DiskUsagePercent, &diskReadBytes, &diskWriteBytes,
			&m.NetworkBytesSent, &m.NetworkBytesRecv, &m.NetworkPacketsSent, &m.NetworkPacketsRecv,
			&uptimeSeconds, &processCount)
		if err != nil {
			return nil, err
		}
		
		// Handle NULL values
		if memoryAvailableBytes.Valid {
			m.MemoryAvailableBytes = uint64(memoryAvailableBytes.Int64)
		}
		if diskReadBytes.Valid {
			m.DiskReadBytes = uint64(diskReadBytes.Int64)
		}
		if diskWriteBytes.Valid {
			m.DiskWriteBytes = uint64(diskWriteBytes.Int64)
		}
		if uptimeSeconds.Valid {
			m.UptimeSeconds = int(uptimeSeconds.Int64)
		}
		if processCount.Valid {
			m.ProcessCount = int(processCount.Int64)
		}
		
		metrics = append(metrics, m)
	}
	
	return metrics, nil
}

// AppSettings represents application settings
type AppSettings struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SaveAppSetting saves a single app setting for a user
func (s *DatabaseService) SaveAppSetting(userID int, key, value, category string) error {
	if category == "" {
		category = "general"
	}
	
	now := time.Now()
	
	// First try to update existing setting
	updateQuery := `UPDATE app_settings SET value = ?, updated_at = ? WHERE user_id = ? AND key = ?`
	result, err := s.db.Exec(updateQuery, value, now, userID, key)
	if err != nil {
		return err
	}
	
	// Check if any rows were affected
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	// If no rows were affected, insert a new record
	if rowsAffected == 0 {
		insertQuery := `INSERT INTO app_settings (user_id, key, value, category, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`
		_, err = s.db.Exec(insertQuery, userID, key, value, category, now, now)
	}
	
	return err
}

// LoadAppSettings loads all app settings for a user
func (s *DatabaseService) LoadAppSettings(userID int) ([]AppSettings, error) {
	query := `SELECT id, user_id, key, value, category, created_at, updated_at FROM app_settings WHERE user_id = ? ORDER BY category, key`
	
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var settings []AppSettings
	for rows.Next() {
		var setting AppSettings
		err := rows.Scan(
			&setting.ID, &setting.UserID, &setting.Key, &setting.Value,
			&setting.Category, &setting.CreatedAt, &setting.UpdatedAt)
		if err != nil {
			return nil, err
		}
		settings = append(settings, setting)
	}
	
	return settings, nil
}

// LoadAppSetting loads a specific app setting for a user
func (s *DatabaseService) LoadAppSetting(userID int, key string) (*AppSettings, error) {
	query := `SELECT id, user_id, key, value, category, created_at, updated_at FROM app_settings WHERE user_id = ? AND key = ?`
	
	var setting AppSettings
	err := s.db.QueryRow(query, userID, key).Scan(
		&setting.ID, &setting.UserID, &setting.Key, &setting.Value,
		&setting.Category, &setting.CreatedAt, &setting.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Setting not found
		}
		return nil, err
	}
	
	return &setting, nil
}

// DeleteAppSetting deletes a specific app setting for a user
func (s *DatabaseService) DeleteAppSetting(userID int, key string) error {
	query := `DELETE FROM app_settings WHERE user_id = ? AND key = ?`
	_, err := s.db.Exec(query, userID, key)
	return err
}

// SaveContainer saves or updates a container in the database
func (s *DatabaseService) SaveContainer(hostID, containerID, name, image, imageID, status, state string) error {
	now := time.Now()
	
	// Use UPSERT logic: try to update existing record first
	updateQuery := `UPDATE containers SET 
		name = ?, image = ?, image_id = ?, status = ?, state = ?, last_seen = ?
		WHERE host_id = ? AND container_id = ?`
	
	result, err := s.db.Exec(updateQuery, name, image, imageID, status, state, now, hostID, containerID)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	// If no rows were affected, insert a new record
	if rowsAffected == 0 {
		insertQuery := `INSERT INTO containers (
			host_id, container_id, name, image, image_id, status, state, 
			created_at, last_seen, started_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		
		var startedAt *time.Time
		if status == "running" {
			startedAt = &now
		}
		
		_, err = s.db.Exec(insertQuery, 
			hostID, containerID, name, image, imageID, status, state,
			now, now, startedAt)
	}
	
	return err
}

// LoadContainers loads all containers from the database
func (s *DatabaseService) LoadContainers(hostID string) ([]ContainerDB, error) {
	query := `SELECT container_id, name, image, image_id, status, state, 
		started_at, finished_at, last_seen, created_at
		FROM containers WHERE host_id = ? ORDER BY last_seen DESC`
	
	rows, err := s.db.Query(query, hostID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var containers []ContainerDB
	for rows.Next() {
		var c ContainerDB
		var startedAt, finishedAt sql.NullTime
		
		err := rows.Scan(
			&c.ContainerID, &c.Name, &c.Image, &c.ImageID, &c.Status, &c.State,
			&startedAt, &finishedAt, &c.LastSeen, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		
		if startedAt.Valid {
			c.StartedAt = &startedAt.Time
		}
		if finishedAt.Valid {
			c.FinishedAt = &finishedAt.Time
		}
		
		containers = append(containers, c)
	}
	
	return containers, nil
}

// ContainerDB represents a container in the database
type ContainerDB struct {
	ID          int        `json:"id"`
	HostID      string     `json:"host_id"`
	ContainerID string     `json:"container_id"`
	Name        string     `json:"name"`
	Image       string     `json:"image"`
	ImageID     string     `json:"image_id"`
	Status      string     `json:"status"`
	State       string     `json:"state"`
	StartedAt   *time.Time `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	LastSeen    time.Time  `json:"last_seen"`
	CreatedAt   time.Time  `json:"created_at"`
} 