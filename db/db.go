package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"dockscope/backend/utils"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the database with all required tables
func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./data/dockscope.db")
	if err != nil {
		return nil, err
	}

	// Create tables
	tables := []string{
		// Original tables
		`CREATE TABLE IF NOT EXISTS containers (
			id TEXT PRIMARY KEY,
			name TEXT,
			image TEXT,
			status TEXT,
			created_at DATETIME,
			updated_at DATETIME
		)`,
		
		`CREATE TABLE IF NOT EXISTS metrics (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			container_id TEXT,
			cpu_usage REAL,
			memory_usage REAL,
			network_in INTEGER,
			network_out INTEGER,
			timestamp DATETIME,
			FOREIGN KEY (container_id) REFERENCES containers (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS logs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			container_id TEXT,
			message TEXT,
			level TEXT,
			timestamp DATETIME,
			FOREIGN KEY (container_id) REFERENCES containers (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS alert_rules (
			id TEXT PRIMARY KEY,
			name TEXT,
			type TEXT,
			threshold REAL,
			status TEXT,
			container_id TEXT,
			email TEXT,
			slack_webhook TEXT,
			created_at DATETIME,
			updated_at DATETIME
		)`,
		
		`CREATE TABLE IF NOT EXISTS alert_events (
			id TEXT PRIMARY KEY,
			rule_id TEXT,
			container_id TEXT,
			message TEXT,
			severity TEXT,
			timestamp DATETIME,
			status TEXT,
			FOREIGN KEY (rule_id) REFERENCES alert_rules (id),
			FOREIGN KEY (container_id) REFERENCES containers (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			status TEXT NOT NULL DEFAULT 'active',
			permissions TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			last_login DATETIME
		)`,
		
		// Security tables
		`CREATE TABLE IF NOT EXISTS security_scans (
			id TEXT PRIMARY KEY,
			container_id TEXT,
			image_name TEXT,
			scan_date DATETIME,
			risk_level TEXT,
			status TEXT,
			FOREIGN KEY (container_id) REFERENCES containers (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS compliance_reports (
			id TEXT PRIMARY KEY,
			report_type TEXT,
			generated_at DATETIME,
			status TEXT
		)`,
		
		`CREATE TABLE IF NOT EXISTS compliance_findings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			report_id TEXT,
			finding_id TEXT,
			category TEXT,
			severity TEXT,
			description TEXT,
			recommendation TEXT,
			status TEXT,
			FOREIGN KEY (report_id) REFERENCES compliance_reports (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS access_logs (
			id TEXT PRIMARY KEY,
			user_id TEXT,
			action TEXT,
			resource TEXT,
			ip_address TEXT,
			user_agent TEXT,
			timestamp DATETIME,
			status TEXT,
			details TEXT
		)`,
		
		`CREATE TABLE IF NOT EXISTS smtp_settings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			enabled BOOLEAN DEFAULT FALSE,
			host TEXT,
			port INTEGER DEFAULT 587,
			username TEXT,
			password TEXT,
			from_email TEXT,
			from_name TEXT,
			use_tls BOOLEAN DEFAULT TRUE,
			use_ssl BOOLEAN DEFAULT FALSE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Enhanced alerts tables
		`CREATE TABLE IF NOT EXISTS enhanced_alerts (
			id TEXT PRIMARY KEY,
			name TEXT,
			type TEXT,
			threshold REAL,
			status TEXT,
			channels TEXT,
			escalation TEXT,
			acknowledged BOOLEAN,
			last_triggered DATETIME,
			triggered_count INTEGER,
			created_at DATETIME,
			updated_at DATETIME
		)`,
		
		`CREATE TABLE IF NOT EXISTS alert_events (
			id TEXT PRIMARY KEY,
			alert_id TEXT,
			message TEXT,
			severity TEXT,
			timestamp DATETIME,
			status TEXT,
			channels TEXT,
			FOREIGN KEY (alert_id) REFERENCES enhanced_alerts (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS notification_channels (
			id TEXT PRIMARY KEY,
			type TEXT,
			name TEXT,
			config TEXT,
			enabled BOOLEAN,
			created_at DATETIME
		)`,
		
		// Infrastructure tables
		`CREATE TABLE IF NOT EXISTS docker_hosts (
			id TEXT PRIMARY KEY,
			name TEXT,
			ip_address TEXT,
			port INTEGER,
			status TEXT,
			version TEXT,
			os TEXT,
			architecture TEXT,
			cpu_count INTEGER,
			memory_total INTEGER,
			disk_total INTEGER,
			last_seen DATETIME,
			created_at DATETIME,
			updated_at DATETIME
		)`,
		
		`CREATE TABLE IF NOT EXISTS host_health (
			id TEXT PRIMARY KEY,
			host_id TEXT,
			cpu_usage REAL,
			memory_usage REAL,
			disk_usage REAL,
			network_in INTEGER,
			network_out INTEGER,
			load_average TEXT,
			temperature REAL,
			timestamp DATETIME,
			FOREIGN KEY (host_id) REFERENCES docker_hosts (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS services (
			id TEXT PRIMARY KEY,
			host_id TEXT,
			name TEXT,
			type TEXT,
			port INTEGER,
			protocol TEXT,
			status TEXT,
			version TEXT,
			endpoints TEXT,
			discovered_at DATETIME,
			FOREIGN KEY (host_id) REFERENCES docker_hosts (id)
		)`,
		
		`CREATE TABLE IF NOT EXISTS load_balancers (
			id TEXT PRIMARY KEY,
			name TEXT,
			type TEXT,
			status TEXT,
			algorithm TEXT,
			backends TEXT,
			health_check TEXT,
			created_at DATETIME
		)`,
		
		`CREATE TABLE IF NOT EXISTS backups (
			id TEXT PRIMARY KEY,
			container_id TEXT,
			host_id TEXT,
			name TEXT,
			type TEXT,
			size INTEGER,
			status TEXT,
			path TEXT,
			created_at DATETIME,
			expires_at DATETIME,
			FOREIGN KEY (container_id) REFERENCES containers (id),
			FOREIGN KEY (host_id) REFERENCES docker_hosts (id)
		)`,
		
		// Activities table
		`CREATE TABLE IF NOT EXISTS activities (
			id TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			title TEXT NOT NULL,
			description TEXT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
			user_id TEXT,
			container_id TEXT,
			severity TEXT DEFAULT 'info',
			metadata TEXT,
			FOREIGN KEY (user_id) REFERENCES users (id),
			FOREIGN KEY (container_id) REFERENCES containers (id)
		)`,
	}

	for _, table := range tables {
		_, err := db.Exec(table)
		if err != nil {
			log.Printf("Error creating table: %v", err)
			return nil, err
		}
	}

	// Run migrations
	err = MigrateAlertRules(db)
	if err != nil {
		log.Printf("Error running alert rules migration: %v", err)
	}

	// Insert default admin user with proper password hashing
	hashedPassword, err := utils.HashPassword("Admin123!", 12) // Default password that should be changed
	if err != nil {
		log.Printf("Error hashing default password: %v", err)
		hashedPassword = "hashed_password_placeholder" // Fallback
	}
	
	_, err = db.Exec(`
		INSERT OR IGNORE INTO users (id, name, email, password_hash, role, status, permissions, created_at, updated_at)
		VALUES ('admin-1', 'Admin User', 'admin@dockscope.com', ?, 'admin', 'active', '{"dashboard":true,"containers":true,"logs":true,"alerts":true,"users":true,"admin":true}', datetime('now'), datetime('now'))
	`, hashedPassword)

	if err != nil {
		log.Printf("Error inserting default user: %v", err)
	}

	// Insert sample notification channels
	_, err = db.Exec(`
		INSERT OR IGNORE INTO notification_channels (id, type, name, config, enabled, created_at)
		VALUES 
		('channel-1', 'email', 'Default Email', '{"smtp_host":"smtp.gmail.com","smtp_port":587}', 1, datetime('now')),
		('channel-2', 'slack', 'Slack Alerts', '{"webhook_url":"https://hooks.slack.com/services/YOUR_WORKSPACE/YOUR_CHANNEL/YOUR_TOKEN","channel":"#alerts"}', 0, datetime('now')),
		('channel-3', 'teams', 'Teams Notifications', '{"webhook_url":"https://your-org.webhook.office.com/webhookb2/YOUR_WEBHOOK_URL","channel":"General"}', 0, datetime('now'))
	`)

	if err != nil {
		log.Printf("Error inserting notification channels: %v", err)
	}

	// Initialize sample users
	initializeSampleUsers(db)

	fmt.Println("Database initialized successfully")
	return db, nil
}

// SaveAlertRule saves an alert rule to the database
func SaveAlertRule(db *sql.DB, rule AlertRule) error {
	query := `
		INSERT OR REPLACE INTO alert_rules 
		(id, name, type, threshold, status, container_id, email, slack_webhook, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))
	`
	
	_, err := db.Exec(query, rule.ID, rule.Name, rule.Type, rule.Threshold, rule.Status, rule.ContainerID, rule.Email, rule.SlackWebhook)
	return err
}

// LoadAlertRules loads all alert rules from the database
func LoadAlertRules(db *sql.DB) ([]AlertRule, error) {
	query := `SELECT id, name, type, threshold, status, container_id, email, slack_webhook FROM alert_rules`
	
	log.Printf("Executing query: %s", query)
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Error executing query: %v", err)
		return nil, err
	}
	defer rows.Close()
	
	var rules []AlertRule
	for rows.Next() {
		var rule AlertRule
		var containerIDNull, emailNull, slackWebhookNull sql.NullString
		err := rows.Scan(&rule.ID, &rule.Name, &rule.Type, &rule.Threshold, &rule.Status, &containerIDNull, &emailNull, &slackWebhookNull)
		if err != nil {
			log.Printf("Error scanning alert rule: %v", err)
			return nil, err
		}
		
		// Convert NULL values to empty strings
		if containerIDNull.Valid {
			rule.ContainerID = containerIDNull.String
		} else {
			rule.ContainerID = ""
		}
		
		if emailNull.Valid {
			rule.Email = emailNull.String
		} else {
			rule.Email = ""
		}
		
		if slackWebhookNull.Valid {
			rule.SlackWebhook = slackWebhookNull.String
		} else {
			rule.SlackWebhook = ""
		}
		
		log.Printf("Loaded rule: %+v", rule)
		rules = append(rules, rule)
	}
	
	log.Printf("Loaded %d alert rules", len(rules))
	return rules, nil
}

// DeleteAlertRule deletes an alert rule from the database
func DeleteAlertRule(db *sql.DB, ruleID string) error {
	query := `DELETE FROM alert_rules WHERE id = ?`
	_, err := db.Exec(query, ruleID)
	return err
}

// MigrateAlertRules adds missing columns to existing alert_rules table
func MigrateAlertRules(db *sql.DB) error {
	// Check if email column exists
	var emailExists bool
	err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('alert_rules') WHERE name='email'").Scan(&emailExists)
	if err != nil {
		return err
	}
	
	if !emailExists {
		_, err = db.Exec("ALTER TABLE alert_rules ADD COLUMN email TEXT")
		if err != nil {
			return err
		}
	}
	
	// Check if slack_webhook column exists
	var slackExists bool
	err = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('alert_rules') WHERE name='slack_webhook'").Scan(&slackExists)
	if err != nil {
		return err
	}
	
	if !slackExists {
		_, err = db.Exec("ALTER TABLE alert_rules ADD COLUMN slack_webhook TEXT")
		if err != nil {
			return err
		}
	}
	
	// Check if container_id column exists
	var containerIDExists bool
	err = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('alert_rules') WHERE name='container_id'").Scan(&containerIDExists)
	if err != nil {
		return err
	}
	
	if !containerIDExists {
		_, err = db.Exec("ALTER TABLE alert_rules ADD COLUMN container_id TEXT")
		if err != nil {
			return err
		}
	}
	
	return nil
}

// AlertRule represents an alert rule in the database
type AlertRule struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Type         string  `json:"type"`
	Threshold    float64 `json:"threshold"`
	Status       string  `json:"status"`
	ContainerID  string  `json:"container_id"`
	Email        string  `json:"email"`
	SlackWebhook string  `json:"slack_webhook"`
}

// User represents a user in the system
type User struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash,omitempty"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	Permissions  string    `json:"permissions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
}

// UserSession represents a user session
type UserSession struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	SessionToken string    `json:"session_token"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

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

// Activity represents a system activity
type Activity struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Timestamp   time.Time              `json:"timestamp"`
	UserID      string                 `json:"user_id,omitempty"`
	ContainerID string                 `json:"container_id,omitempty"`
	Severity    string                 `json:"severity"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// initializeSampleUsers adds sample users to the database
func initializeSampleUsers(db *sql.DB) {
	// Check if users already exist
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil || count > 0 {
		return // Already has data or error occurred
	}

	// Sample users with different roles and permissions
	sampleUsers := []User{
		{
			ID:          "user-1",
			Name:        "Admin User",
			Email:       "admin@dockscope.com",
			Role:        "admin",
			Status:      "active",
			Permissions: `{"dashboard":true,"containers":true,"logs":true,"alerts":true,"users":true,"admin":true}`,
			CreatedAt:   time.Now().AddDate(0, -1, 0),
			UpdatedAt:   time.Now(),
			LastLogin:   &time.Time{},
		},
		{
			ID:          "user-2",
			Name:        "John Developer",
			Email:       "john@company.com",
			Role:        "developer",
			Status:      "active",
			Permissions: `{"dashboard":true,"containers":true,"logs":true,"alerts":true,"users":false,"admin":false}`,
			CreatedAt:   time.Now().AddDate(0, -2, 0),
			UpdatedAt:   time.Now(),
			LastLogin:   &time.Time{},
		},
		{
			ID:          "user-3",
			Name:        "Sarah Operator",
			Email:       "sarah@company.com",
			Role:        "operator",
			Status:      "active",
			Permissions: `{"dashboard":true,"containers":true,"logs":false,"alerts":true,"users":false,"admin":false}`,
			CreatedAt:   time.Now().AddDate(0, -1, -5),
			UpdatedAt:   time.Now(),
			LastLogin:   &time.Time{},
		},
		{
			ID:          "user-4",
			Name:        "Mike Viewer",
			Email:       "mike@company.com",
			Role:        "viewer",
			Status:      "inactive",
			Permissions: `{"dashboard":true,"containers":false,"logs":false,"alerts":false,"users":false,"admin":false}`,
			CreatedAt:   time.Now().AddDate(0, -3, 0),
			UpdatedAt:   time.Now(),
			LastLogin:   nil, // No last login for inactive user
		},
	}

	// Insert sample users
	for _, user := range sampleUsers {
		var lastLogin interface{}
		if user.LastLogin != nil {
			lastLogin = user.LastLogin.Format("2006-01-02 15:04:05")
		} else {
			lastLogin = nil
		}
		
		_, err := db.Exec(`
			INSERT INTO users (id, name, email, password_hash, role, status, permissions, created_at, updated_at, last_login)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, user.ID, user.Name, user.Email, "hashed_password_placeholder", user.Role, user.Status, user.Permissions, user.CreatedAt, user.UpdatedAt, lastLogin)
		
		if err != nil {
			fmt.Printf("Error inserting sample user %s: %v\n", user.ID, err)
		}
	}
}

// SaveUser saves a user to the database
func SaveUser(db *sql.DB, user User) error {
	// Hash the password if it's not already hashed
	passwordHash := user.PasswordHash
	if passwordHash == "" || len(passwordHash) < 10 { // Simple check if it's not hashed
		hashedPassword, err := utils.HashPassword(user.PasswordHash, 12)
		if err != nil {
			return fmt.Errorf("failed to hash password: %w", err)
		}
		passwordHash = hashedPassword
	}
	
	_, err := db.Exec(`
		INSERT OR REPLACE INTO users (id, name, email, password_hash, role, status, permissions, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, user.ID, user.Name, user.Email, passwordHash, user.Role, user.Status, user.Permissions, user.CreatedAt, user.UpdatedAt)
	return err
}

// LoadUsers loads all users from the database
func LoadUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query(`
		SELECT id, name, email, role, status, permissions, created_at, updated_at, last_login
		FROM users
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		var lastLogin sql.NullTime
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.Status, &user.Permissions, &user.CreatedAt, &user.UpdatedAt, &lastLogin)
		if err != nil {
			continue
		}
		if lastLogin.Valid {
			user.LastLogin = &lastLogin.Time
		}
		users = append(users, user)
	}
	return users, nil
}

// DeleteUser deletes a user from the database
func DeleteUser(db *sql.DB, userID string) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", userID)
	return err
}

// GetUserByEmail gets a user by email
func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	var user User
	var lastLogin sql.NullTime
	err := db.QueryRow(`
		SELECT id, name, email, role, status, permissions, created_at, updated_at, last_login
		FROM users WHERE email = ?
	`, email).Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.Status, &user.Permissions, &user.CreatedAt, &user.UpdatedAt, &lastLogin)
	
	if err != nil {
		return nil, err
	}
	
	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}
	
	return &user, nil
}

// UpdateLastLogin updates the last login time for a user
func UpdateLastLogin(db *sql.DB, userID string) error {
	query := `UPDATE users SET last_login = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := db.Exec(query, userID)
	return err
}

// SaveSmtpSettings saves SMTP settings to the database
func SaveSmtpSettings(db *sql.DB, settings SmtpSettings) error {
	// Check if settings already exist
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM smtp_settings").Scan(&count)
	if err != nil {
		log.Printf("[DB] Error checking SMTP settings count: %v", err)
		return err
	}

	log.Printf("[DB] SMTP settings count: %d", count)

	if count == 0 {
		// Insert new settings
		query := `INSERT INTO smtp_settings (enabled, host, port, username, password, from_email, from_name, use_tls, use_ssl, created_at, updated_at) 
				  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`
		log.Printf("[DB] Inserting new SMTP settings: enabled=%v, host=%s, port=%d", settings.Enabled, settings.Host, settings.Port)
		_, err = db.Exec(query, settings.Enabled, settings.Host, settings.Port, settings.Username, settings.Password, settings.FromEmail, settings.FromName, settings.UseTLS, settings.UseSSL)
		if err != nil {
			log.Printf("[DB] Error inserting SMTP settings: %v", err)
		}
	} else {
		// Update existing settings
		query := `UPDATE smtp_settings SET enabled = ?, host = ?, port = ?, username = ?, password = ?, from_email = ?, from_name = ?, use_tls = ?, use_ssl = ?, updated_at = CURRENT_TIMESTAMP WHERE id = 1`
		log.Printf("[DB] Updating existing SMTP settings: enabled=%v, host=%s, port=%d", settings.Enabled, settings.Host, settings.Port)
		_, err = db.Exec(query, settings.Enabled, settings.Host, settings.Port, settings.Username, settings.Password, settings.FromEmail, settings.FromName, settings.UseTLS, settings.UseSSL)
		if err != nil {
			log.Printf("[DB] Error updating SMTP settings: %v", err)
		}
	}
	
	if err != nil {
		log.Printf("[DB] Error saving SMTP settings: %v", err)
		return err
	}
	
	log.Printf("[DB] SMTP settings saved successfully")
	return err
}

// LoadSmtpSettings loads SMTP settings from the database
func LoadSmtpSettings(db *sql.DB) (*SmtpSettings, error) {
	query := `SELECT id, enabled, host, port, username, password, from_email, from_name, use_tls, use_ssl, created_at, updated_at FROM smtp_settings LIMIT 1`
	
	var settings SmtpSettings
	err := db.QueryRow(query).Scan(
		&settings.ID,
		&settings.Enabled,
		&settings.Host,
		&settings.Port,
		&settings.Username,
		&settings.Password,
		&settings.FromEmail,
		&settings.FromName,
		&settings.UseTLS,
		&settings.UseSSL,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		// Return default settings if none exist
		return &SmtpSettings{
			ID:        0,
			Enabled:   false,
			Host:      "",
			Port:      587,
			Username:  "",
			Password:  "",
			FromEmail: "",
			FromName:  "DockScope Alerts",
			UseTLS:    true,
			UseSSL:    false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	}
	
	return &settings, err
}

// SaveActivity saves an activity to the database
func SaveActivity(db *sql.DB, activity Activity) error {
	// Convert metadata to JSON string
	var metadataJSON string
	if activity.Metadata != nil {
		metadataBytes, err := json.Marshal(activity.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = string(metadataBytes)
	}

	query := `
		INSERT INTO activities (id, type, title, description, timestamp, user_id, container_id, severity, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	_, err := db.Exec(query, 
		activity.ID, 
		activity.Type, 
		activity.Title, 
		activity.Description, 
		activity.Timestamp, 
		activity.UserID, 
		activity.ContainerID, 
		activity.Severity, 
		metadataJSON,
	)
	return err
}

// LoadActivities loads activities from the database
func LoadActivities(db *sql.DB, limit int) ([]Activity, error) {
	query := `
		SELECT id, type, title, description, timestamp, user_id, container_id, severity, metadata
		FROM activities
		ORDER BY timestamp DESC
		LIMIT ?
	`
	
	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []Activity
	for rows.Next() {
		var activity Activity
		var userID, containerID, metadataJSON sql.NullString
		
		err := rows.Scan(
			&activity.ID,
			&activity.Type,
			&activity.Title,
			&activity.Description,
			&activity.Timestamp,
			&userID,
			&containerID,
			&activity.Severity,
			&metadataJSON,
		)
		if err != nil {
			continue
		}

		// Set optional fields
		if userID.Valid {
			activity.UserID = userID.String
		}
		if containerID.Valid {
			activity.ContainerID = containerID.String
		}
		if metadataJSON.Valid && metadataJSON.String != "" {
			var metadata map[string]interface{}
			if err := json.Unmarshal([]byte(metadataJSON.String), &metadata); err == nil {
				activity.Metadata = metadata
			}
		}

		activities = append(activities, activity)
	}

	return activities, nil
}

// DeleteActivity deletes an activity from the database
func DeleteActivity(db *sql.DB, activityID string) error {
	query := `DELETE FROM activities WHERE id = ?`
	_, err := db.Exec(query, activityID)
	return err
}

