# 🗄️ DockSkope Database Migration Guide

## Overview

DockSkope has been migrated from InfluxDB to a more flexible database system that supports both **SQLite** (default) and **PostgreSQL**. This migration provides better portability, easier deployment, and comprehensive data management capabilities.

## 🚀 Key Benefits

### **Multi-Database Support**

- **SQLite**: Lightweight, file-based database (default)
- **PostgreSQL**: Enterprise-grade database for production deployments
- **Automatic Migration**: Seamless schema migration and data conversion

### **Comprehensive Schema**

- **Licensing & Subscription**: Support for future monetization
- **Multi-Agent Architecture**: Track multiple Docker hosts
- **Time-Series Metrics**: Efficient storage of performance data
- **Audit & Security**: Complete audit trails and security scanning
- **Notifications**: Multi-channel alert system
- **Backup & Restore**: Automated backup management

### **Enterprise Features**

- **Role-Based Access Control**: Granular user permissions
- **Audit Logging**: Complete action history
- **Security Scanning**: Container vulnerability assessment
- **Data Retention**: Configurable data cleanup policies

## 📊 Database Schema

### **Core Tables**

#### **1. Licensing & Users**

```sql
licenses          -- License management and subscription data
users             -- User accounts and authentication
user_sessions     -- Active user sessions
```

#### **2. Infrastructure**

```sql
hosts             -- Docker hosts and agents
agents            -- Agent configuration and status
containers        -- Container metadata and state
```

#### **3. Metrics & Monitoring**

```sql
container_metrics -- Time-series container performance data
system_metrics    -- Host system performance data
container_logs    -- Container log storage
system_logs       -- System and application logs
```

#### **4. Alerts & Events**

```sql
alert_rules       -- Alert configuration and thresholds
alert_events      -- Alert history and status
system_events     -- System event tracking
```

#### **5. Security & Audit**

```sql
audit_logs        -- User action audit trail
security_scans    -- Container security scan results
```

#### **6. Notifications**

```sql
notification_channels -- Email, Slack, webhook configurations
notifications         -- Notification delivery tracking
```

#### **7. Backup & Maintenance**

```sql
backup_jobs       -- Backup job management
migrations        -- Database migration tracking
```

## 🔧 Configuration

### **Environment Variables**

Copy `env.example` to `.env` and configure:

```bash
# Database Type: "sqlite" or "postgres"
DB_TYPE=sqlite

# SQLite Configuration (default)
DB_PATH=./data/dockscope.db

# PostgreSQL Configuration (when DB_TYPE=postgres)
DB_HOST=localhost
DB_PORT=5432
DB_USER=dockscope
DB_PASSWORD=your_password
DB_NAME=dockscope
DB_SSLMODE=disable
```

### **Quick Start**

#### **SQLite (Default)**

```bash
# No additional setup required
DB_TYPE=sqlite
DB_PATH=./data/dockscope.db
```

#### **PostgreSQL**

```bash
# Install PostgreSQL
sudo apt-get install postgresql postgresql-contrib

# Create database and user
sudo -u postgres psql
CREATE DATABASE dockscope;
CREATE USER dockscope WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE dockscope TO dockscope;
\q

# Configure environment
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=dockscope
DB_PASSWORD=your_password
DB_NAME=dockscope
DB_SSLMODE=disable
```

## 🔄 Migration Process

### **Automatic Migration**

The system automatically handles migration when starting:

```bash
# Start the application
go run main.go
```

**Migration Steps:**

1. **Database Connection**: Connects to configured database
2. **Schema Creation**: Creates all required tables
3. **Data Migration**: Migrates existing data (if any)
4. **Index Creation**: Creates performance indexes
5. **Initial Data**: Inserts default users and configurations

### **Manual Migration**

For advanced users, you can run migrations manually:

```go
// In your Go code
dbConfig := db.FromEnvironment()
database, err := db.InitDB(dbConfig)
if err != nil {
    log.Fatal(err)
}

// Run migrations
if err := db.RunMigrations(database, dbConfig.Type); err != nil {
    log.Fatal(err)
}
```

## 📈 Performance Optimization

### **Indexes**

The schema includes optimized indexes for:

- **Time-series queries**: `timestamp` indexes on metrics tables
- **Host-based queries**: `host_id` indexes for multi-agent support
- **Container lookups**: `container_id` indexes for fast container operations
- **Audit trails**: `user_id` and `action` indexes for security queries

### **Data Retention**

Configure automatic data cleanup:

```bash
# Retention periods (in days)
CONTAINER_METRICS_RETENTION=7
SYSTEM_METRICS_RETENTION=30
CONTAINER_LOGS_RETENTION=7
SYSTEM_LOGS_RETENTION=30
AUDIT_LOGS_RETENTION=90
ALERT_EVENTS_RETENTION=30
```

### **Manual Cleanup**

```bash
# Clean up old data via API
curl -X POST http://localhost:9448/db/cleanup
```

## 🔒 Security Features

### **Authentication**

- **JWT Tokens**: Secure session management
- **Password Hashing**: bcrypt with configurable cost
- **Session Timeout**: Configurable session expiration

### **Authorization**

- **Role-Based Access**: admin, devops, viewer, user roles
- **Granular Permissions**: JSON-based permission system
- **Resource-Level Access**: Container and host-level permissions

### **Audit Trail**

- **User Actions**: Complete log of all user operations
- **System Events**: Track system changes and events
- **Security Scans**: Container vulnerability assessment

## 📊 Monitoring & Maintenance

### **Database Statistics**

Check database health:

```bash
# Get database statistics
curl http://localhost:9448/db/stats
```

**Response:**

```json
{
  "status": "ok",
  "data": {
    "hosts_count": 2,
    "containers_count": 5,
    "container_metrics_count": 15000,
    "system_metrics_count": 5000,
    "audit_logs_count": 150,
    "database_size_mb": 45.2
  }
}
```

### **Backup & Restore**

#### **SQLite Backup**

```bash
# Automatic backup
cp ./data/dockscope.db ./backups/dockscope-$(date +%Y%m%d-%H%M%S).db

# Restore
cp ./backups/dockscope-20231201-143022.db ./data/dockscope.db
```

#### **PostgreSQL Backup**

```bash
# Create backup
pg_dump -h localhost -U dockscope dockscope > backup.sql

# Restore
psql -h localhost -U dockscope dockscope < backup.sql
```

## 🚀 Production Deployment

### **PostgreSQL for Production**

For production deployments, use PostgreSQL:

```bash
# Install PostgreSQL
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib

# Configure PostgreSQL
sudo -u postgres psql
ALTER USER postgres PASSWORD 'your_secure_password';
CREATE DATABASE dockscope;
CREATE USER dockscope WITH PASSWORD 'your_app_password';
GRANT ALL PRIVILEGES ON DATABASE dockscope TO dockscope;
\q

# Configure application
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=dockscope
DB_PASSWORD=your_app_password
DB_NAME=dockscope
DB_SSLMODE=require
```

### **High Availability**

For HA deployments:

1. **Database Clustering**: Use PostgreSQL clustering (Patroni, etc.)
2. **Connection Pooling**: Configure PgBouncer for connection management
3. **Backup Strategy**: Automated backups with point-in-time recovery
4. **Monitoring**: Database monitoring and alerting

### **Performance Tuning**

#### **PostgreSQL Tuning**

```sql
-- Increase shared buffers
ALTER SYSTEM SET shared_buffers = '256MB';

-- Optimize work memory
ALTER SYSTEM SET work_mem = '4MB';

-- Enable parallel queries
ALTER SYSTEM SET max_parallel_workers_per_gather = 2;

-- Reload configuration
SELECT pg_reload_conf();
```

#### **Application Tuning**

```bash
# Connection pool settings
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# Metrics collection interval
METRICS_INTERVAL=30
```

## 🔧 Troubleshooting

### **Common Issues**

#### **Connection Errors**

```bash
# Check database connectivity
psql -h localhost -U dockscope -d dockscope

# Verify environment variables
echo $DB_TYPE
echo $DB_HOST
echo $DB_PORT
```

#### **Migration Errors**

```bash
# Check migration status
curl http://localhost:9448/db/migrations

# Reset migrations (development only)
DELETE FROM migrations;
```

#### **Performance Issues**

```bash
# Check database size
curl http://localhost:9448/db/stats

# Clean up old data
curl -X POST http://localhost:9448/db/cleanup
```

### **Logs**

Check application logs for database errors:

```bash
# View application logs
tail -f ./logs/dockscope.log

# Check PostgreSQL logs
sudo tail -f /var/log/postgresql/postgresql-*.log
```

## 📚 API Reference

### **Database Management Endpoints**

#### **Get Database Statistics**

```http
GET /db/stats
```

#### **Clean Up Old Data**

```http
POST /db/cleanup
```

#### **Get Migration Status**

```http
GET /db/migrations
```

### **Health Check**

```http
GET /health
```

**Response:**

```json
{
  "status": "ok",
  "database": "postgres",
  "database_healthy": true,
  "tables": {
    "hosts": 2,
    "containers": 5,
    "metrics": 15000
  }
}
```

## 🎯 Future Enhancements

### **Planned Features**

- **TimescaleDB Integration**: Native time-series support for PostgreSQL
- **Database Sharding**: Horizontal scaling for large deployments
- **Real-time Replication**: Multi-region database replication
- **Advanced Analytics**: Built-in analytics and reporting
- **Data Export**: Export data in various formats (CSV, JSON, etc.)

### **Enterprise Features**

- **LDAP/SSO Integration**: Enterprise authentication
- **Advanced Backup**: Incremental and differential backups
- **Data Encryption**: At-rest and in-transit encryption
- **Compliance Reporting**: Built-in compliance and audit reports

## 🤝 Support

For database-related issues:

1. **Check Logs**: Review application and database logs
2. **Verify Configuration**: Ensure environment variables are correct
3. **Test Connectivity**: Verify database connectivity
4. **Check Migration Status**: Ensure all migrations completed successfully

---

**DockSkope Database Migration** provides a robust, scalable foundation for container management and monitoring with enterprise-grade features and easy deployment options.
