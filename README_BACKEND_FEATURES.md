# 🚀 DockScope Backend Features

## 🔐 Security & Compliance Features

### Container Vulnerability Scanning

- **Endpoint**: `POST /security/scan`
- **Description**: Scans containers for security vulnerabilities
- **Request Body**:

```json
{
  "container_id": "container-123",
  "image_name": "nginx:latest"
}
```

- **Response**: Returns scan results with CVE details, risk levels, and recommendations

### Compliance Reports

- **Endpoint**: `POST /security/compliance/report`
- **Description**: Generates compliance reports for security standards
- **Request Body**:

```json
{
  "report_type": "CIS_Docker_Benchmark"
}
```

- **Response**: Returns compliance findings and summary

### Access Logs & Audit Trail

- **Endpoint**: `POST /security/access/log`
- **Description**: Logs user activity for audit purposes
- **Request Body**:

```json
{
  "user_id": "user-123",
  "username": "admin",
  "action": "CREATE_CONTAINER",
  "resource": "/containers",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "status": "SUCCESS"
}
```

### SSL Certificate Management

- **Endpoint**: `GET /security/ssl/certificates`
- **Description**: Monitors SSL certificate expiration and validity

## 🔔 Enhanced Alerting System

### Multi-Channel Notifications

- **Endpoint**: `POST /enhanced-alerts`
- **Description**: Creates alerts with multiple notification channels
- **Request Body**:

```json
{
  "name": "High CPU Alert",
  "type": "cpu_usage",
  "threshold": 80.0,
  "channels": ["email", "slack", "teams"],
  "escalation": "immediate"
}
```

### Alert Acknowledgment

- **Endpoint**: `POST /enhanced-alerts/acknowledge`
- **Description**: Acknowledges alerts to prevent spam

### Notification Channels

- **Endpoint**: `POST /notification-channels`
- **Description**: Configures notification channels (Email, Slack, Teams, Webhook)
- **Request Body**:

```json
{
  "type": "slack",
  "name": "Slack Alerts",
  "config": {
    "webhook_url": "https://hooks.slack.com/services/xxx",
    "channel": "#alerts"
  },
  "enabled": true
}
```

### Alert Events History

- **Endpoint**: `GET /enhanced-alerts/events`
- **Description**: Retrieves alert event history

## 🐳 Infrastructure Management

### Multi-Host Support

- **Endpoint**: `POST /infrastructure/hosts`
- **Description**: Registers Docker hosts for monitoring
- **Request Body**:

```json
{
  "name": "Production Server 1",
  "ip_address": "192.168.1.100",
  "port": 2375,
  "version": "20.10.0",
  "os": "Ubuntu 20.04",
  "architecture": "x86_64",
  "cpu_count": 8,
  "memory_total": 16777216,
  "disk_total": 107374182400
}
```

### Host Health Monitoring

- **Endpoint**: `POST /infrastructure/hosts/health`
- **Description**: Updates host health metrics
- **Request Body**:

```json
{
  "host_id": "host-123",
  "cpu_usage": 45.2,
  "memory_usage": 67.8,
  "disk_usage": 23.1,
  "network_in": 1024000,
  "network_out": 512000,
  "load_average": [1.2, 1.1, 0.9],
  "temperature": 45.5
}
```

### Service Discovery

- **Endpoint**: `POST /infrastructure/services`
- **Description**: Discovers services running on hosts
- **Request Body**:

```json
{
  "host_id": "host-123"
}
```

### Load Balancer Management

- **Endpoint**: `POST /infrastructure/load-balancers`
- **Description**: Creates and manages load balancers
- **Request Body**:

```json
{
  "name": "Web Load Balancer",
  "type": "nginx",
  "algorithm": "round_robin",
  "backends": [
    {
      "name": "web-1",
      "address": "192.168.1.10",
      "port": 80,
      "weight": 1
    }
  ],
  "health_check": {
    "path": "/health",
    "interval": 30,
    "timeout": 5,
    "retries": 3
  }
}
```

### Backup Management

- **Endpoint**: `POST /infrastructure/backups`
- **Description**: Creates container backups
- **Request Body**:

```json
{
  "container_id": "container-123",
  "host_id": "host-123",
  "name": "Daily Backup",
  "type": "full"
}
```

## 📊 Database Schema

### Security Tables

```sql
-- Security scans
CREATE TABLE security_scans (
  id TEXT PRIMARY KEY,
  container_id TEXT,
  image_name TEXT,
  scan_date DATETIME,
  risk_level TEXT,
  status TEXT
);

-- Compliance reports
CREATE TABLE compliance_reports (
  id TEXT PRIMARY KEY,
  report_type TEXT,
  generated_at DATETIME,
  status TEXT
);

-- Access logs
CREATE TABLE access_logs (
  id TEXT PRIMARY KEY,
  user_id TEXT,
  username TEXT,
  action TEXT,
  resource TEXT,
  ip_address TEXT,
  user_agent TEXT,
  timestamp DATETIME,
  status TEXT
);
```

### Enhanced Alerts Tables

```sql
-- Enhanced alerts
CREATE TABLE enhanced_alerts (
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
);

-- Alert events
CREATE TABLE alert_events (
  id TEXT PRIMARY KEY,
  alert_id TEXT,
  message TEXT,
  severity TEXT,
  timestamp DATETIME,
  status TEXT,
  channels TEXT
);

-- Notification channels
CREATE TABLE notification_channels (
  id TEXT PRIMARY KEY,
  type TEXT,
  name TEXT,
  config TEXT,
  enabled BOOLEAN,
  created_at DATETIME
);
```

### Infrastructure Tables

```sql
-- Docker hosts
CREATE TABLE docker_hosts (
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
);

-- Host health
CREATE TABLE host_health (
  id TEXT PRIMARY KEY,
  host_id TEXT,
  cpu_usage REAL,
  memory_usage REAL,
  disk_usage REAL,
  network_in INTEGER,
  network_out INTEGER,
  load_average TEXT,
  temperature REAL,
  timestamp DATETIME
);

-- Services
CREATE TABLE services (
  id TEXT PRIMARY KEY,
  host_id TEXT,
  name TEXT,
  type TEXT,
  port INTEGER,
  protocol TEXT,
  status TEXT,
  version TEXT,
  endpoints TEXT,
  discovered_at DATETIME
);

-- Load balancers
CREATE TABLE load_balancers (
  id TEXT PRIMARY KEY,
  name TEXT,
  type TEXT,
  status TEXT,
  algorithm TEXT,
  backends TEXT,
  health_check TEXT,
  created_at DATETIME
);

-- Backups
CREATE TABLE backups (
  id TEXT PRIMARY KEY,
  container_id TEXT,
  host_id TEXT,
  name TEXT,
  type TEXT,
  size INTEGER,
  status TEXT,
  path TEXT,
  created_at DATETIME,
  expires_at DATETIME
);
```

## 🚀 Getting Started

1. **Install Dependencies**:

```bash
go mod tidy
```

2. **Run the Server**:

```bash
go run main.go
```

3. **Test Endpoints**:

```bash
# Test security scan
curl -X POST http://localhost:9448/security/scan \
  -H "Content-Type: application/json" \
  -d '{"container_id":"test","image_name":"nginx:latest"}'

# Test enhanced alert
curl -X POST http://localhost:9448/enhanced-alerts \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Alert","type":"cpu_usage","threshold":80,"channels":["email"]}'

# Test host registration
curl -X POST http://localhost:9448/infrastructure/hosts \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Host","ip_address":"192.168.1.100","port":2375}'
```

## 🔧 Configuration

### Environment Variables

```bash
# Database
DB_PATH=./data/dockscope.db

# Security
SECURITY_SCAN_INTERVAL=3600
COMPLIANCE_CHECK_INTERVAL=86400

# Alerts
ALERT_RETENTION_DAYS=30
NOTIFICATION_TIMEOUT=30

# Infrastructure
HOST_HEALTH_INTERVAL=60
SERVICE_DISCOVERY_INTERVAL=300
BACKUP_RETENTION_DAYS=90
```

## 📈 Monitoring & Metrics

The backend provides comprehensive monitoring through:

- Host health metrics
- Container performance data
- Security scan results
- Alert event tracking
- Access log analytics

All data is stored in SQLite for easy querying and analysis.

## 🔒 Security Considerations

- All endpoints use CORS middleware
- Access logs track all user activities
- SSL certificate monitoring prevents expiration issues
- Container vulnerability scanning identifies security risks
- Compliance reports ensure adherence to security standards

## 🚀 Future Enhancements

- Real-time WebSocket notifications
- Advanced threat detection
- Automated remediation actions
- Integration with external security tools
- Machine learning for anomaly detection
