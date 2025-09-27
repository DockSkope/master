-- DockSkope Database Schema
-- Compatible with both PostgreSQL and SQLite
-- Supports licensing, multi-agent, time-series metrics, and enterprise features

-- ============================================================================
-- 1. LICENSING & SUBSCRIPTION
-- ============================================================================

CREATE TABLE IF NOT EXISTS licenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    org_name TEXT NOT NULL,
    license_key TEXT NOT NULL UNIQUE,
    plan TEXT NOT NULL CHECK (plan IN ('free', 'pro', 'enterprise')),
    max_hosts INTEGER NOT NULL DEFAULT 1,
    expiry TIMESTAMP NOT NULL,
    issued_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    features JSON,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'suspended'))
);

-- ============================================================================
-- 2. USERS & AUTHENTICATION
-- ============================================================================

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('admin', 'devops', 'viewer', 'user')),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    permissions JSON,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP
);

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

-- ============================================================================
-- 3. HOSTS & AGENTS
-- ============================================================================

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
    capabilities JSON,
    metadata JSON
);

CREATE TABLE IF NOT EXISTS agents (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    agent_id TEXT UNIQUE NOT NULL,
    version TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'error')),
    last_seen TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    config JSON,
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
);

-- ============================================================================
-- 4. CONTAINERS
-- ============================================================================

CREATE TABLE IF NOT EXISTS containers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    container_id TEXT NOT NULL,
    name TEXT NOT NULL,
    image TEXT NOT NULL,
    image_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('running', 'stopped', 'paused', 'created', 'exited')),
    state TEXT,
    labels JSON,
    ports JSON,
    volumes JSON,
    networks JSON,
    env_vars JSON,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    last_seen TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    metadata JSON,
    UNIQUE(host_id, container_id),
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
);

-- ============================================================================
-- 5. METRICS (Time-series data)
-- ============================================================================

CREATE TABLE IF NOT EXISTS container_metrics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    container_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    cpu_usage_percent REAL,
    cpu_limit REAL,
    cpu_throttling_periods INTEGER,
    cpu_throttled_periods INTEGER,
    
    memory_usage_bytes INTEGER,
    memory_limit_bytes INTEGER,
    memory_usage_percent REAL,
    
    network_rx_bytes INTEGER,
    network_tx_bytes INTEGER,
    network_rx_packets INTEGER,
    network_tx_packets INTEGER,
    network_rx_errors INTEGER,
    network_tx_errors INTEGER,
    
    disk_read_bytes INTEGER,
    disk_write_bytes INTEGER,
    disk_read_operations INTEGER,
    disk_write_operations INTEGER,
    
    process_count INTEGER,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS system_metrics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    cpu_usage_percent REAL,
    cpu_core_count INTEGER,
    cpu_load_average_1m REAL,
    cpu_load_average_5m REAL,
    cpu_load_average_15m REAL,
    
    memory_total_bytes INTEGER,
    memory_used_bytes INTEGER,
    memory_free_bytes INTEGER,
    memory_usage_percent REAL,
    memory_available_bytes INTEGER,
    
    disk_total_bytes INTEGER,
    disk_used_bytes INTEGER,
    disk_free_bytes INTEGER,
    disk_usage_percent REAL,
    disk_read_bytes INTEGER,
    disk_write_bytes INTEGER,
    
    network_bytes_sent INTEGER,
    network_bytes_recv INTEGER,
    network_packets_sent INTEGER,
    network_packets_recv INTEGER,
    
    uptime_seconds INTEGER,
    process_count INTEGER,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
);

-- ============================================================================
-- 6. LOGS
-- ============================================================================

CREATE TABLE IF NOT EXISTS container_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    container_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    log_level TEXT CHECK (log_level IN ('debug', 'info', 'warn', 'error', 'fatal')),
    message TEXT NOT NULL,
    source TEXT,
    line_number INTEGER,
    metadata JSON,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS system_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    log_level TEXT CHECK (log_level IN ('debug', 'info', 'warn', 'error', 'fatal')),
    component TEXT,
    message TEXT NOT NULL,
    metadata JSON,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE
);

-- ============================================================================
-- 7. ALERTS & EVENTS
-- ============================================================================

CREATE TABLE IF NOT EXISTS alert_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    host_id TEXT,
    container_id TEXT,
    metric_type TEXT NOT NULL CHECK (metric_type IN ('cpu', 'memory', 'disk', 'network', 'log_pattern', 'custom')),
    condition TEXT NOT NULL,
    threshold REAL,
    operator TEXT CHECK (operator IN ('>', '<', '>=', '<=', '=', '!=')),
    duration TEXT,
    severity TEXT NOT NULL DEFAULT 'warning' CHECK (severity IN ('info', 'warning', 'critical')),
    enabled BOOLEAN NOT NULL DEFAULT 1,
    notification_channels JSON,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS alert_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    alert_rule_id INTEGER NOT NULL,
    host_id TEXT NOT NULL,
    container_id TEXT,
    status TEXT NOT NULL CHECK (status IN ('fired', 'resolved', 'acknowledged')),
    severity TEXT NOT NULL,
    message TEXT NOT NULL,
    value REAL,
    triggered_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resolved_at TIMESTAMP,
    acknowledged_at TIMESTAMP,
    acknowledged_by INTEGER,
    notification_sent BOOLEAN DEFAULT 0,
    
    FOREIGN KEY (alert_rule_id) REFERENCES alert_rules (id) ON DELETE CASCADE,
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE,
    FOREIGN KEY (acknowledged_by) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS system_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    container_id TEXT,
    event_type TEXT NOT NULL CHECK (event_type IN (
        'agent_connected', 'agent_disconnected', 'container_started', 'container_stopped',
        'container_created', 'container_removed', 'image_pulled', 'system_error'
    )),
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    details JSON,
    severity TEXT DEFAULT 'info' CHECK (severity IN ('info', 'warning', 'error')),
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
);

-- ============================================================================
-- 8. AUDIT & SECURITY
-- ============================================================================

CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    action TEXT NOT NULL,
    resource_type TEXT,
    resource_id TEXT,
    details JSON,
    ip_address TEXT,
    user_agent TEXT,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS security_scans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    host_id TEXT NOT NULL,
    container_id TEXT,
    image_name TEXT,
    scan_type TEXT NOT NULL CHECK (scan_type IN ('vulnerability', 'malware', 'compliance')),
    scan_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    risk_level TEXT CHECK (risk_level IN ('low', 'medium', 'high', 'critical')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    findings JSON,
    report_url TEXT,
    
    FOREIGN KEY (host_id) REFERENCES hosts (host_id) ON DELETE CASCADE,
    FOREIGN KEY (container_id) REFERENCES containers (container_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS compliance_reports (
    id TEXT PRIMARY KEY,
    report_type TEXT NOT NULL,
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status TEXT NOT NULL DEFAULT 'completed' CHECK (status IN ('generating', 'completed', 'failed'))
);

-- ============================================================================
-- 9. NOTIFICATIONS
-- ============================================================================

CREATE TABLE IF NOT EXISTS notification_channels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('email', 'slack', 'webhook', 'sms', 'pagerduty')),
    config JSON NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    channel_id INTEGER NOT NULL,
    alert_event_id INTEGER,
    message TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
    sent_at TIMESTAMP,
    error_message TEXT,
    
    FOREIGN KEY (channel_id) REFERENCES notification_channels (id) ON DELETE CASCADE,
    FOREIGN KEY (alert_event_id) REFERENCES alert_events (id) ON DELETE CASCADE
);

-- ============================================================================
-- 10. BACKUP & RESTORE
-- ============================================================================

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

-- ============================================================================
-- INDEXES FOR PERFORMANCE
-- ============================================================================

-- Container metrics indexes
CREATE INDEX IF NOT EXISTS idx_container_metrics_host_time ON container_metrics(host_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_container_metrics_container_time ON container_metrics(container_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_container_metrics_timestamp ON container_metrics(timestamp);

-- System metrics indexes
CREATE INDEX IF NOT EXISTS idx_system_metrics_host_time ON system_metrics(host_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_system_metrics_timestamp ON system_metrics(timestamp);

-- Log indexes
CREATE INDEX IF NOT EXISTS idx_container_logs_host_time ON container_logs(host_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_container_logs_container_time ON container_logs(container_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_container_logs_level_time ON container_logs(log_level, timestamp);
CREATE INDEX IF NOT EXISTS idx_system_logs_host_time ON system_logs(host_id, timestamp);

-- Alert indexes
CREATE INDEX IF NOT EXISTS idx_alert_events_rule_time ON alert_events(alert_rule_id, triggered_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_host_time ON alert_events(host_id, triggered_at);
CREATE INDEX IF NOT EXISTS idx_alert_events_status ON alert_events(status);

-- Audit indexes
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_time ON audit_logs(user_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action_time ON audit_logs(action, timestamp);

-- Container indexes
CREATE INDEX IF NOT EXISTS idx_containers_host_status ON containers(host_id, status);
CREATE INDEX IF NOT EXISTS idx_containers_status ON containers(status);

-- Host indexes
CREATE INDEX IF NOT EXISTS idx_hosts_status ON hosts(status);
CREATE INDEX IF NOT EXISTS idx_hosts_last_seen ON hosts(last_seen);

-- ============================================================================
-- INITIAL DATA
-- ============================================================================

-- Insert default admin user (password: admin123)
INSERT OR IGNORE INTO users (username, email, password_hash, role, status) 
VALUES ('admin', 'admin@dockscope.local', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin', 'active');

-- Insert default free license
INSERT OR IGNORE INTO licenses (org_name, license_key, plan, max_hosts, expiry) 
VALUES ('Default Organization', 'FREE-LICENSE-KEY', 'free', 1, datetime('now', '+10 years'));

-- Insert default notification channel
INSERT OR IGNORE INTO notification_channels (name, type, config) 
VALUES ('Default Email', 'email', '{"smtp_host": "localhost", "smtp_port": 587, "username": "", "password": "", "from_email": "alerts@dockscope.local"}');

-- ============================================================================
-- APP SETTINGS TABLE
-- ============================================================================

CREATE TABLE IF NOT EXISTS app_settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    category TEXT DEFAULT 'general',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    UNIQUE (user_id, key)
);

-- Create index for efficient lookups
CREATE INDEX IF NOT EXISTS idx_app_settings_user_key ON app_settings(user_id, key);
CREATE INDEX IF NOT EXISTS idx_app_settings_category ON app_settings(category); 