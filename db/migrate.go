package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Migration represents a database migration
type Migration struct {
	ID          int
	Name        string
	Description string
	SQL         string
	CreatedAt   time.Time
}

// MigrationHistory tracks executed migrations
type MigrationHistory struct {
	ID        int
	Name      string
	ExecutedAt time.Time
	Status    string
	Error     string
}

// RunMigrations executes all pending migrations
func RunMigrations(db *sql.DB, dbType string) error {
	log.Println("🔄 Starting database migrations...")
	
	// Create migrations table if it doesn't exist
	if err := createMigrationsTable(db, dbType); err != nil {
		return fmt.Errorf("failed to create migrations table: %v", err)
	}
	
	// Define all migrations
	migrations := []Migration{
		{
			ID:          1,
			Name:        "001_initial_schema",
			Description: "Create initial comprehensive schema",
			SQL:         getInitialSchemaSQL(dbType),
		},
		{
			ID:          2,
			Name:        "002_add_licensing",
			Description: "Add licensing and subscription tables",
			SQL:         getLicensingSchemaSQL(dbType),
		},
		{
			ID:          3,
			Name:        "003_add_audit_logs",
			Description: "Add audit logging and security tables",
			SQL:         getAuditSchemaSQL(dbType),
		},
		{
			ID:          4,
			Name:        "004_add_notifications",
			Description: "Add notification channels and events",
			SQL:         getNotificationSchemaSQL(dbType),
		},
		{
			ID:          5,
			Name:        "005_add_backup_restore",
			Description: "Add backup and restore functionality",
			SQL:         getBackupSchemaSQL(dbType),
		},
	}
	
	// Execute each migration
	for _, migration := range migrations {
		if err := executeMigration(db, migration, dbType); err != nil {
			return fmt.Errorf("migration %s failed: %v", migration.Name, err)
		}
	}
	
	log.Println("✅ All migrations completed successfully")
	return nil
}

// createMigrationsTable creates the migrations tracking table
func createMigrationsTable(db *sql.DB, dbType string) error {
	var sql string
	if dbType == "sqlite" {
		sql = `
			CREATE TABLE IF NOT EXISTS migrations (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL UNIQUE,
				executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				status TEXT NOT NULL DEFAULT 'completed',
				error TEXT
			)
		`
	} else {
		sql = `
			CREATE TABLE IF NOT EXISTS migrations (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL UNIQUE,
				executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				status TEXT NOT NULL DEFAULT 'completed',
				error TEXT
			)
		`
	}
	
	_, err := db.Exec(sql)
	return err
}

// executeMigration executes a single migration
func executeMigration(db *sql.DB, migration Migration, dbType string) error {
	// Check if migration already executed
	var count int
	query := "SELECT COUNT(*) FROM migrations WHERE name = ?"
	if dbType == "postgres" {
		query = "SELECT COUNT(*) FROM migrations WHERE name = $1"
	}
	
	err := db.QueryRow(query, migration.Name).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check migration status: %v", err)
	}
	
	if count > 0 {
		log.Printf("⏭️  Migration %s already executed, skipping", migration.Name)
		return nil
	}
	
	log.Printf("🔄 Executing migration: %s - %s", migration.Name, migration.Description)
	
	// Begin transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	
	// Execute migration SQL
	if _, err := tx.Exec(migration.SQL); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to execute migration SQL: %v", err)
	}
	
	// Record migration as completed
	insertQuery := "INSERT INTO migrations (name, status) VALUES (?, 'completed')"
	if dbType == "postgres" {
		insertQuery = "INSERT INTO migrations (name, status) VALUES ($1, 'completed')"
	}
	
	if _, err := tx.Exec(insertQuery, migration.Name); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to record migration: %v", err)
	}
	
	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration: %v", err)
	}
	
	log.Printf("✅ Migration %s completed successfully", migration.Name)
	return nil
}

// getInitialSchemaSQL returns the initial schema SQL
func getInitialSchemaSQL(dbType string) string {
	if dbType == "sqlite" {
		return `
			-- Users table
			CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT NOT NULL UNIQUE,
				email TEXT NOT NULL UNIQUE,
				password_hash TEXT NOT NULL,
				role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'devops', 'viewer', 'user')),
				status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
				permissions TEXT,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				last_login TIMESTAMP
			);
			
			-- Hosts table
			CREATE TABLE IF NOT EXISTS hosts (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				host_id TEXT UNIQUE NOT NULL,
				hostname TEXT NOT NULL,
				ip_address TEXT,
				os TEXT,
				os_version TEXT,
				docker_version TEXT,
				status TEXT NOT NULL DEFAULT 'offline' CHECK (status IN ('online', 'offline', 'maintenance')),
				registered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				last_seen TIMESTAMP,
				last_heartbeat TIMESTAMP,
				agent_version TEXT,
				capabilities TEXT,
				metadata TEXT
			);
			
			-- Containers table
			CREATE TABLE IF NOT EXISTS containers (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				host_id TEXT NOT NULL,
				container_id TEXT NOT NULL,
				name TEXT NOT NULL,
				image TEXT NOT NULL,
				image_id TEXT,
				status TEXT NOT NULL CHECK (status IN ('running', 'stopped', 'paused', 'created', 'exited')),
				state TEXT,
				labels TEXT,
				ports TEXT,
				volumes TEXT,
				networks TEXT,
				env_vars TEXT,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				started_at TIMESTAMP,
				finished_at TIMESTAMP,
				last_seen TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				metadata TEXT,
				UNIQUE(host_id, container_id),
				FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
			);
		`
	} else {
		return `
			-- Users table
			CREATE TABLE IF NOT EXISTS users (
				id SERIAL PRIMARY KEY,
				username TEXT NOT NULL UNIQUE,
				email TEXT NOT NULL UNIQUE,
				password_hash TEXT NOT NULL,
				role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'devops', 'viewer', 'user')),
				status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
				permissions JSONB,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				last_login TIMESTAMP
			);
			
			-- Hosts table
			CREATE TABLE IF NOT EXISTS hosts (
				id SERIAL PRIMARY KEY,
				host_id TEXT UNIQUE NOT NULL,
				hostname TEXT NOT NULL,
				ip_address TEXT,
				os TEXT,
				os_version TEXT,
				docker_version TEXT,
				status TEXT NOT NULL DEFAULT 'offline' CHECK (status IN ('online', 'offline', 'maintenance')),
				registered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				last_seen TIMESTAMP,
				last_heartbeat TIMESTAMP,
				agent_version TEXT,
				capabilities JSONB,
				metadata JSONB
			);
			
			-- Containers table
			CREATE TABLE IF NOT EXISTS containers (
				id SERIAL PRIMARY KEY,
				host_id TEXT NOT NULL,
				container_id TEXT NOT NULL,
				name TEXT NOT NULL,
				image TEXT NOT NULL,
				image_id TEXT,
				status TEXT NOT NULL CHECK (status IN ('running', 'stopped', 'paused', 'created', 'exited')),
				state TEXT,
				labels JSONB,
				ports JSONB,
				volumes JSONB,
				networks JSONB,
				env_vars JSONB,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				started_at TIMESTAMP,
				finished_at TIMESTAMP,
				last_seen TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				metadata JSONB,
				UNIQUE(host_id, container_id),
				FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
			);
		`
	}
}

// getLicensingSchemaSQL returns the licensing schema SQL
func getLicensingSchemaSQL(dbType string) string {
	if dbType == "sqlite" {
		return `
			-- Licenses table
			CREATE TABLE IF NOT EXISTS licenses (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				org_name TEXT NOT NULL,
				license_key TEXT NOT NULL UNIQUE,
				plan TEXT NOT NULL CHECK (plan IN ('free', 'pro', 'enterprise')),
				max_hosts INTEGER NOT NULL DEFAULT 1,
				expiry TIMESTAMP NOT NULL,
				issued_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				features TEXT,
				status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'suspended'))
			);
			
			-- User sessions table
			CREATE TABLE IF NOT EXISTS user_sessions (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER NOT NULL,
				token TEXT NOT NULL UNIQUE,
				expires_at TIMESTAMP NOT NULL,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				ip_address TEXT,
				user_agent TEXT,
				FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
			);
		`
	} else {
		return `
			-- Licenses table
			CREATE TABLE IF NOT EXISTS licenses (
				id SERIAL PRIMARY KEY,
				org_name TEXT NOT NULL,
				license_key TEXT NOT NULL UNIQUE,
				plan TEXT NOT NULL CHECK (plan IN ('free', 'pro', 'enterprise')),
				max_hosts INTEGER NOT NULL DEFAULT 1,
				expiry TIMESTAMP NOT NULL,
				issued_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				features JSONB,
				status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'suspended'))
			);
			
			-- User sessions table
			CREATE TABLE IF NOT EXISTS user_sessions (
				id SERIAL PRIMARY KEY,
				user_id INTEGER NOT NULL,
				token TEXT NOT NULL UNIQUE,
				expires_at TIMESTAMP NOT NULL,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				ip_address TEXT,
				user_agent TEXT,
				FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
			);
		`
	}
}

// getAuditSchemaSQL returns the audit schema SQL
func getAuditSchemaSQL(dbType string) string {
	if dbType == "sqlite" {
		return `
			-- Audit logs table
			CREATE TABLE IF NOT EXISTS audit_logs (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id INTEGER,
				action TEXT NOT NULL,
				resource_type TEXT,
				resource_id TEXT,
				details TEXT,
				ip_address TEXT,
				user_agent TEXT,
				timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
			);
			
			-- Security scans table
			CREATE TABLE IF NOT EXISTS security_scans (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				host_id TEXT NOT NULL,
				container_id TEXT,
				image_name TEXT,
				scan_type TEXT NOT NULL CHECK (scan_type IN ('vulnerability', 'malware', 'compliance')),
				scan_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				risk_level TEXT CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
				findings TEXT,
				report_url TEXT,
				FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
				FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
			);
		`
	} else {
		return `
			-- Audit logs table
			CREATE TABLE IF NOT EXISTS audit_logs (
				id SERIAL PRIMARY KEY,
				user_id INTEGER,
				action TEXT NOT NULL,
				resource_type TEXT,
				resource_id TEXT,
				details JSONB,
				ip_address TEXT,
				user_agent TEXT,
				timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
			);
			
			-- Security scans table
			CREATE TABLE IF NOT EXISTS security_scans (
				id SERIAL PRIMARY KEY,
				host_id TEXT NOT NULL,
				container_id TEXT,
				image_name TEXT,
				scan_type TEXT NOT NULL CHECK (scan_type IN ('vulnerability', 'malware', 'compliance')),
				scan_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				risk_level TEXT CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
				findings JSONB,
				report_url TEXT,
				FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
				FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
			);
		`
	}
}

// getNotificationSchemaSQL returns the notification schema SQL
func getNotificationSchemaSQL(dbType string) string {
	if dbType == "sqlite" {
		return `
			-- Notification channels table
			CREATE TABLE IF NOT EXISTS notification_channels (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				type TEXT NOT NULL CHECK (type IN ('email', 'slack', 'webhook', 'sms', 'pagerduty')),
				config TEXT NOT NULL,
				enabled BOOLEAN NOT NULL DEFAULT 1,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
			
			-- Notifications table
			CREATE TABLE IF NOT EXISTS notifications (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				channel_id INTEGER NOT NULL,
				alert_event_id INTEGER,
				message TEXT NOT NULL,
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
				sent_at TIMESTAMP,
				error_message TEXT,
				FOREIGN KEY (channel_id) REFERENCES notification_channels (id) ON DELETE CASCADE
			);
		`
	} else {
		return `
			-- Notification channels table
			CREATE TABLE IF NOT EXISTS notification_channels (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				type TEXT NOT NULL CHECK (type IN ('email', 'slack', 'webhook', 'sms', 'pagerduty')),
				config JSONB NOT NULL,
				enabled BOOLEAN NOT NULL DEFAULT TRUE,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
			);
			
			-- Notifications table
			CREATE TABLE IF NOT EXISTS notifications (
				id SERIAL PRIMARY KEY,
				channel_id INTEGER NOT NULL,
				alert_event_id INTEGER,
				message TEXT NOT NULL,
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
				sent_at TIMESTAMP,
				error_message TEXT,
				FOREIGN KEY (channel_id) REFERENCES notification_channels (id) ON DELETE CASCADE
			);
		`
	}
}

// getBackupSchemaSQL returns the backup schema SQL
func getBackupSchemaSQL(dbType string) string {
	if dbType == "sqlite" {
		return `
			-- Backup jobs table
			CREATE TABLE IF NOT EXISTS backup_jobs (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				type TEXT NOT NULL CHECK (type IN ('full', 'incremental', 'differential')),
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
				storage_location TEXT,
				file_size INTEGER,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				started_at TIMESTAMP,
				completed_at TIMESTAMP,
				error_message TEXT
			);
		`
	} else {
		return `
			-- Backup jobs table
			CREATE TABLE IF NOT EXISTS backup_jobs (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				type TEXT NOT NULL CHECK (type IN ('full', 'incremental', 'differential')),
				status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
				storage_location TEXT,
				file_size INTEGER,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				started_at TIMESTAMP,
				completed_at TIMESTAMP,
				error_message TEXT
			);
		`
	}
}

// GetMigrationStatus returns the status of all migrations
func GetMigrationStatus(db *sql.DB) ([]MigrationHistory, error) {
	query := `
		SELECT id, name, executed_at, status, error 
		FROM migrations 
		ORDER BY id
	`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query migrations: %v", err)
	}
	defer rows.Close()
	
	var migrations []MigrationHistory
	for rows.Next() {
		var migration MigrationHistory
		err := rows.Scan(&migration.ID, &migration.Name, &migration.ExecutedAt, &migration.Status, &migration.Error)
		if err != nil {
			return nil, fmt.Errorf("failed to scan migration row: %v", err)
		}
		migrations = append(migrations, migration)
	}
	
	return migrations, nil
} 