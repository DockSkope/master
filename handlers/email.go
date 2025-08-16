package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"time"

	"dockscope/backend/db"

	"context"
	"strings"

	dockertypes "github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

// SendEmailNotification sends email using Gmail SMTP
func SendEmailNotification(to, subject, body string) error {
	from := "ranawatapplication@gmail.com"
	password := "" // Use Gmail App Password

	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Construct the email message
	msg := []byte("To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" + body + "\r\n")

	// Set up authentication info
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// Send the email
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	return nil
}

// SendHTMLEmailNotification sends HTML email using the configured SMTP settings
func SendHTMLEmailNotification(to, subject, htmlBody string) error {
	// Use the global dbInstance from alerts.go
	if dbInstance == nil {
		return fmt.Errorf("database instance not initialized")
	}

	// Create SMTP handler
	smtpHandler := NewSmtpHandler(dbInstance)

	// Send HTML email
	err := smtpHandler.SendEmail([]string{to}, subject, htmlBody)
	if err != nil {
		return fmt.Errorf("failed to send HTML email: %w", err)
	}

	return nil
}

// createHTMLAlertEmail creates HTML email content for alerts
func createHTMLAlertEmail(rule db.AlertRule, message string) string {
	containerName := resolveContainerName(rule.ContainerID)
	severityColor := "#dc2626" // red for critical
	severityText := "CRITICAL"
	
	// Determine severity based on alert type
	if rule.Type == "high_cpu" {
		severityColor = "#ea580c" // orange
		severityText = "HIGH CPU"
	} else if rule.Type == "high_memory" {
		severityColor = "#dc2626" // red
		severityText = "HIGH MEMORY"
	}

	html := fmt.Sprintf(`
<html>
<head>
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <title>DockScope Alert</title>
</head>
<body style="font-family: Arial, Helvetica, sans-serif; margin: 0; padding: 20px; background-color: #f4f4f4;">
    <table width="100%%" cellpadding="0" cellspacing="0" style="max-width: 600px; margin: 0 auto; background-color: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
        <!-- Header -->
        <tr>
            <td style="background-color: %s; color: white; padding: 20px; text-align: center;">
                <h1 style="margin: 0; font-size: 24px; font-weight: bold;">🚨 DockScope Alert</h1>
                <p style="margin: 10px 0 0 0; font-size: 16px; font-weight: bold;">%s</p>
            </td>
        </tr>
        
        <!-- Content -->
        <tr>
            <td style="padding: 20px;">
                <!-- Alert Message -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin-bottom: 15px; border-left: 4px solid %s;">
                    <h2 style="margin: 0 0 10px 0; color: #1f2937; font-size: 18px;">Alert Triggered</h2>
                    <p style="margin: 0; color: #6b7280; font-size: 14px;">%s</p>
                </div>
                
                <!-- Alert Details -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin-bottom: 15px;">
                    <h3 style="margin: 0 0 10px 0; color: #1f2937; font-size: 16px;">Alert Details</h3>
                    <table width="100%%" cellpadding="5" cellspacing="0">
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%%;">Container Name:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%%;">Container ID:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Alert Type:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Threshold:</td>
                            <td style="color: #1f2937;">%.2f</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: %s;">Severity:</td>
                            <td style="color: %s; font-weight: bold;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Time:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                    </table>
                </div>
                
                <!-- Alert Rule -->
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px;">
                    <h3 style="margin: 0 0 10px 0; color: #1f2937; font-size: 16px;">Alert Rule</h3>
                    <table width="100%%" cellpadding="5" cellspacing="0">
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%%;">Rule Name:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Status:</td>
                            <td style="color: #1f2937;">%s</td>
                        </tr>
                    </table>
                </div>
            </td>
        </tr>
        
        <!-- Footer -->
        <tr>
            <td style="background-color: #f9fafb; padding: 15px; text-align: center;">
                <p style="margin: 0; color: #6b7280; font-size: 12px;">This alert was sent by DockScope monitoring system</p>
                <p style="margin: 5px 0 0 0; color: #9ca3af; font-size: 11px;">Time: %s</p>
            </td>
        </tr>
    </table>
</body>
</html>
        `, 
		severityColor,
		severityText,
		severityColor,
		message,
		containerName,
		rule.ContainerID,
		rule.Type,
		rule.Threshold,
		severityColor,
		severityColor,
		severityText,
		time.Now().Format("2006-01-02 15:04:05"),
		rule.Name,
		rule.Status,
		time.Now().Format("2006-01-02 15:04:05"),
	)

	return html
}

// resolveContainerName attempts to resolve a Docker container name from an ID or short ID.
// Falls back to the given ID when resolution fails.
func resolveContainerName(containerID string) string {
    if strings.TrimSpace(containerID) == "" {
        return "All Containers"
    }

    ctx := context.Background()
    cli, err := client.NewClientWithOpts(client.FromEnv)
    if err != nil {
        return containerID
    }
    defer cli.Close()

    // Try direct inspect first (works with full or short IDs in most setups)
    if inspect, err := cli.ContainerInspect(ctx, containerID); err == nil {
        name := strings.TrimPrefix(inspect.Name, "/")
        if name != "" {
            return name
        }
    }

    // Fallback: list and match prefix
    if list, err := cli.ContainerList(ctx, dockertypes.ContainerListOptions{All: true}); err == nil {
        for _, c := range list {
            if strings.HasPrefix(c.ID, containerID) {
                if len(c.Names) > 0 {
                    n := strings.TrimPrefix(c.Names[0], "/")
                    if n != "" {
                        return n
                    }
                }
                break
            }
        }
    }

    return containerID
}

// TestHTMLEmail sends a test HTML email
func TestHTMLEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		To      string `json:"to"`
		Subject string `json:"subject"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if request.To == "" {
		request.To = "test@example.com"
	}
	if request.Subject == "" {
		request.Subject = "DockScope HTML Email Test"
	}

	// Create test HTML content
	testHTML := `
<html>
<head>
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <title>DockScope Test Email</title>
</head>
<body style="font-family: Arial, Helvetica, sans-serif; margin: 0; padding: 20px; background-color: #f4f4f4;">
    <table width="100%" cellpadding="0" cellspacing="0" style="max-width: 600px; margin: 0 auto; background-color: white; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.1);">
        <!-- Header -->
        <tr>
            <td style="background-color: #2563eb; color: white; padding: 20px; text-align: center;">
                <h1 style="margin: 0; font-size: 24px; font-weight: bold;">🐳 DockScope Test</h1>
                <p style="margin: 10px 0 0 0; font-size: 16px; font-weight: bold;">HTML Email Test</p>
            </td>
        </tr>
        
        <!-- Content -->
        <tr>
            <td style="padding: 20px;">
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin-bottom: 15px; border-left: 4px solid #2563eb;">
                    <h2 style="margin: 0 0 10px 0; color: #1f2937; font-size: 18px;">Test Email</h2>
                    <p style="margin: 0; color: #6b7280; font-size: 14px;">This is a test HTML email from DockScope to verify that HTML rendering is working correctly.</p>
                </div>
                
                <div style="background-color: #f8f9fa; padding: 15px; border-radius: 5px;">
                    <h3 style="margin: 0 0 10px 0; color: #1f2937; font-size: 16px;">Test Details</h3>
                    <table width="100%" cellpadding="5" cellspacing="0">
                        <tr>
                            <td style="font-weight: bold; color: #374151; width: 40%;">Test Type:</td>
                            <td style="color: #1f2937;">HTML Email Rendering</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Status:</td>
                            <td style="color: #059669; font-weight: bold;">✅ Working</td>
                        </tr>
                        <tr>
                            <td style="font-weight: bold; color: #374151;">Time:</td>
                            <td style="color: #1f2937;">` + time.Now().Format("2006-01-02 15:04:05") + `</td>
                        </tr>
                    </table>
                </div>
            </td>
        </tr>
        
        <!-- Footer -->
        <tr>
            <td style="background-color: #f9fafb; padding: 15px; text-align: center;">
                <p style="margin: 0; color: #6b7280; font-size: 12px;">This is a test email from DockScope monitoring system</p>
                <p style="margin: 5px 0 0 0; color: #9ca3af; font-size: 11px;">Time: ` + time.Now().Format("2006-01-02 15:04:05") + `</p>
            </td>
        </tr>
    </table>
</body>
</html>
`

	// Send the test email
	err := SendHTMLEmailNotification(request.To, request.Subject, testHTML)
	if err != nil {
		log.Printf("Failed to send test HTML email: %v", err)
		http.Error(w, fmt.Sprintf("Failed to send test email: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Test HTML email sent successfully",
		"to":      request.To,
	})
}

// createTestHTMLEmail builds a simple HTML body used for test notifications
func createTestHTMLEmail(message string) string {
    return `
<html>
<head>
    <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
    <title>DockScope Test Notification</title>
    <style>
        body { font-family: Arial, Helvetica, sans-serif; background-color: #f4f4f4; margin: 0; padding: 20px; }
        .card { max-width: 600px; margin: 0 auto; background: #ffffff; border-radius: 8px; overflow: hidden; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        .header { background: #2563eb; color: #ffffff; padding: 16px 20px; text-align: center; }
        .content { padding: 20px; color: #1f2937; }
        .footer { background: #f9fafb; padding: 12px 16px; text-align: center; color: #6b7280; font-size: 12px; }
        .hint { color: #6b7280; font-size: 14px; }
    </style>
    </head>
    <body>
        <div class="card">
            <div class="header">
                <h1 style="margin:0; font-size:22px;">🐳 DockScope Test</h1>
                <p style="margin:6px 0 0 0; font-size:14px;">Email Notification</p>
            </div>
            <div class="content">
                <h2 style="margin-top:0; font-size:18px;">Test Email</h2>
                <p class="hint">` + message + `</p>
            </div>
            <div class="footer">
                Sent by DockScope • ` + time.Now().Format("2006-01-02 15:04:05") + `
            </div>
        </div>
    </body>
    </html>`
}
