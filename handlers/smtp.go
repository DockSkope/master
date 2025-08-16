package handlers

import (
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"regexp"
	"strings"
	"time"

	"dockscope/backend/db"
)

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

type SmtpHandler struct {
	db *sql.DB
}

func NewSmtpHandler(db *sql.DB) *SmtpHandler {
	return &SmtpHandler{db: db}
}

// GetSmtpSettingsHandler returns current SMTP settings
func (h *SmtpHandler) GetSmtpSettingsHandler(w http.ResponseWriter, r *http.Request) {
	settings, err := db.LoadSmtpSettings(h.db)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to load SMTP settings: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

// SaveSmtpSettingsHandler saves SMTP settings
func (h *SmtpHandler) SaveSmtpSettingsHandler(w http.ResponseWriter, r *http.Request) {
	var settings SmtpSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		log.Printf("[SMTP] Invalid request body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	log.Printf("[SMTP] Received settings: %+v", settings)

	// Convert to db.SmtpSettings
	dbSettings := db.SmtpSettings{
		ID:        settings.ID,
		Enabled:   settings.Enabled,
		Host:      settings.Host,
		Port:      settings.Port,
		Username:  settings.Username,
		Password:  settings.Password,
		FromEmail: settings.FromEmail,
		FromName:  settings.FromName,
		UseTLS:    settings.UseTLS,
		UseSSL:    settings.UseSSL,
		CreatedAt: settings.CreatedAt,
		UpdatedAt: settings.UpdatedAt,
	}
	log.Printf("[SMTP] Saving to DB: %+v", dbSettings)

	if err := db.SaveSmtpSettings(h.db, dbSettings); err != nil {
		log.Printf("[SMTP] Failed to save SMTP settings: %v", err)
		http.Error(w, fmt.Sprintf("Failed to save SMTP settings: %v", err), http.StatusInternalServerError)
		return
	}
	log.Printf("[SMTP] SMTP settings saved successfully")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "SMTP settings saved successfully",
	})
}

// TestSmtpConnectionHandler tests SMTP connection
func (h *SmtpHandler) TestSmtpConnectionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var settings SmtpSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Test SMTP connection
	success, message := h.testSmtpConnection(settings)

	response := map[string]interface{}{
		"success": success,
		"message": message,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// testSmtpConnection tests the SMTP connection
func (h *SmtpHandler) testSmtpConnection(settings SmtpSettings) (bool, string) {
	if !settings.Enabled {
		return false, "SMTP is not enabled"
	}

	if settings.Host == "" || settings.Username == "" || settings.Password == "" {
		return false, "Missing required SMTP settings (host, username, or password)"
	}

	// Test connection
	addr := fmt.Sprintf("%s:%d", settings.Host, settings.Port)
	
	if settings.UseTLS {
		// For port 587, we need to use STARTTLS (not direct TLS)
		if settings.Port == 587 {
			// Connect without TLS first
			conn, err := smtp.Dial(addr)
			if err != nil {
				return false, fmt.Sprintf("SMTP connection failed: %v", err)
			}
			defer conn.Close()
			
			// Start TLS
			if err := conn.StartTLS(&tls.Config{ServerName: settings.Host}); err != nil {
				return false, fmt.Sprintf("SMTP STARTTLS failed: %v", err)
			}
			
			// Test authentication
			auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
			if err := conn.Auth(auth); err != nil {
				return false, fmt.Sprintf("SMTP authentication failed: %v", err)
			}
			
			return true, "SMTP STARTTLS connection test successful"
		} else {
			// For port 465, use direct TLS
			tlsConfig := &tls.Config{
				ServerName: settings.Host,
			}
			conn, err := tls.Dial("tcp", addr, tlsConfig)
			if err != nil {
				return false, fmt.Sprintf("SMTP TLS connection failed: %v", err)
			}
			defer conn.Close()
			
			// Create SMTP client from TLS connection
			client, err := smtp.NewClient(conn, settings.Host)
			if err != nil {
				return false, fmt.Sprintf("SMTP client creation failed: %v", err)
			}
			defer client.Close()
			
			// Test authentication
			auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
			if err := client.Auth(auth); err != nil {
				return false, fmt.Sprintf("SMTP authentication failed: %v", err)
			}
			
			return true, "SMTP TLS connection test successful"
		}
	} else {
		// Use plain connection
		conn, err := smtp.Dial(addr)
		if err != nil {
			return false, fmt.Sprintf("SMTP connection failed: %v", err)
		}
		defer conn.Close()
		
		// Test authentication
		auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
		if err := conn.Auth(auth); err != nil {
			return false, fmt.Sprintf("SMTP authentication failed: %v", err)
		}
		
		return true, "SMTP connection test successful"
	}
}

// SendEmail sends an email using the configured SMTP settings
func (h *SmtpHandler) SendEmail(to []string, subject, body string) error {
	// Load settings from database
	settings, err := db.LoadSmtpSettings(h.db)
	if err != nil {
		return fmt.Errorf("failed to load SMTP settings: %v", err)
	}

	if !settings.Enabled {
		return fmt.Errorf("SMTP is not enabled")
	}

	// Prepare email
	from := settings.FromEmail
	if from == "" {
		from = settings.Username
	}

	// Check if body contains HTML
	isHTML := strings.Contains(body, "<html>") || strings.Contains(body, "<!DOCTYPE html>")
	
	var message string
	if isHTML {
		// Create multipart message with both HTML and text versions
		boundary := "dockScopeEmailBoundary"
		textBody := h.htmlToText(body)
		
		message = fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=\"%s\"\r\nX-Mailer: DockScope\r\n\r\n",
			from, to[0], subject, boundary)
		
		// Add text version
		message += fmt.Sprintf("--%s\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n\r\n",
			boundary, textBody)
		
		// Add HTML version
		message += fmt.Sprintf("--%s\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n\r\n",
			boundary, body)
		
		// End boundary
		message += fmt.Sprintf("--%s--", boundary)
	} else {
		// Plain text message
		message = fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
			from, to[0], subject, body)
	}

	// Send email
	addr := fmt.Sprintf("%s:%d", settings.Host, settings.Port)
	
	if settings.UseTLS {
		// For port 587, use STARTTLS
		if settings.Port == 587 {
			// Connect without TLS first
			conn, err := smtp.Dial(addr)
			if err != nil {
				return fmt.Errorf("failed to connect to SMTP server: %v", err)
			}
			defer conn.Close()
			
			// Start TLS
			if err := conn.StartTLS(&tls.Config{ServerName: settings.Host}); err != nil {
				return fmt.Errorf("SMTP STARTTLS failed: %v", err)
			}
			
			// Authenticate
			auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
			if err := conn.Auth(auth); err != nil {
				return fmt.Errorf("SMTP authentication failed: %v", err)
			}
			
			// Send email
			if err := conn.Mail(from); err != nil {
				return fmt.Errorf("SMTP MAIL command failed: %v", err)
			}
			
			if err := conn.Rcpt(to[0]); err != nil {
				return fmt.Errorf("SMTP RCPT command failed: %v", err)
			}
			
			w, err := conn.Data()
			if err != nil {
				return fmt.Errorf("SMTP DATA command failed: %v", err)
			}
			defer w.Close()
			
			_, err = w.Write([]byte(message))
			if err != nil {
				return fmt.Errorf("failed to write email data: %v", err)
			}
			
				return nil
		} else {
			// For port 465, use direct TLS
			tlsConfig := &tls.Config{
				ServerName: settings.Host,
			}
			conn, err := tls.Dial("tcp", addr, tlsConfig)
			if err != nil {
				return fmt.Errorf("failed to connect to SMTP server: %v", err)
			}
			defer conn.Close()
			
			client, err := smtp.NewClient(conn, settings.Host)
			if err != nil {
				return fmt.Errorf("failed to create SMTP client: %v", err)
			}
			defer client.Close()
			
			auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("SMTP authentication failed: %v", err)
			}
			
			if err := client.Mail(from); err != nil {
				return fmt.Errorf("SMTP MAIL command failed: %v", err)
			}
			
			if err := client.Rcpt(to[0]); err != nil {
				return fmt.Errorf("SMTP RCPT command failed: %v", err)
			}
			
			w, err := client.Data()
			if err != nil {
				return fmt.Errorf("SMTP DATA command failed: %v", err)
			}
			defer w.Close()
			
			_, err = w.Write([]byte(message))
			if err != nil {
				return fmt.Errorf("failed to write email data: %v", err)
			}
			
			return nil
		}
	} else {
		// Use plain connection
		auth := smtp.PlainAuth("", settings.Username, settings.Password, settings.Host)
		return smtp.SendMail(addr, auth, from, to, []byte(message))
	}
}

// htmlToText converts HTML content to plain text
func (h *SmtpHandler) htmlToText(html string) string {
	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]*>`)
	text := re.ReplaceAllString(html, "")
	
	// Replace common HTML entities
	text = strings.ReplaceAll(text, "&nbsp;", " ")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")
	
	// Clean up whitespace
	text = strings.TrimSpace(text)
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	
	return text
} 