package services

import (
	"fmt"
	"log"

	"inventory-management-system/internal/config"
	"inventory-management-system/internal/models"

	"github.com/resend/resend-go/v2"
	"gorm.io/gorm"
)

type NotificationService struct {
	client *resend.Client
	config config.EmailConfig
	db     *gorm.DB
}

type EmailTemplate struct {
	Subject string
	Body    string
}

func NewNotificationService(cfg config.EmailConfig, db *gorm.DB) *NotificationService {
	client := resend.NewClient(cfg.APIKey)

	return &NotificationService{
		client: client,
		config: cfg,
		db:     db,
	}
}

// SendLowStockAlert sends email notification for low stock items
func (s *NotificationService) SendLowStockAlert(item *models.InventoryItem, userEmail string) error {
	template := s.getLowStockTemplate(item)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromEmail),
		To:      []string{userEmail},
		Subject: template.Subject,
		Html:    template.Body,
	}

	_, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("Failed to send low stock alert: %v", err)
		return err
	}

	// Create notification record
	notification := models.Notification{
		UserID: 0, // System notification
		Title:  template.Subject,
		Message: fmt.Sprintf("Item %s (%s) is running low. Current quantity: %d, Reorder threshold: %d",
			item.Name, item.SKU, item.Quantity, item.ReorderThreshold),
		Type: "warning",
	}
	s.db.Create(&notification)

	return nil
}

// SendOrderFulfillmentAlert sends email notification for order fulfillment issues
func (s *NotificationService) SendOrderFulfillmentAlert(orderID uint, reason string, userEmail string) error {
	template := s.getOrderFulfillmentTemplate(orderID, reason)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromEmail),
		To:      []string{userEmail},
		Subject: template.Subject,
		Html:    template.Body,
	}

	_, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("Failed to send order fulfillment alert: %v", err)
		return err
	}

	// Create notification record
	notification := models.Notification{
		UserID:  0, // System notification
		Title:   template.Subject,
		Message: fmt.Sprintf("Order #%d could not be fulfilled: %s", orderID, reason),
		Type:    "error",
	}
	s.db.Create(&notification)

	return nil
}

// SendStockDiscrepancyAlert sends email notification for stock discrepancies
func (s *NotificationService) SendStockDiscrepancyAlert(item *models.InventoryItem, expected, actual int, userEmail string) error {
	template := s.getStockDiscrepancyTemplate(item, expected, actual)

	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromEmail),
		To:      []string{userEmail},
		Subject: template.Subject,
		Html:    template.Body,
	}

	_, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("Failed to send stock discrepancy alert: %v", err)
		return err
	}

	// Create notification record
	notification := models.Notification{
		UserID: 0, // System notification
		Title:  template.Subject,
		Message: fmt.Sprintf("Stock discrepancy detected for %s (%s). Expected: %d, Actual: %d",
			item.Name, item.SKU, expected, actual),
		Type: "error",
	}
	s.db.Create(&notification)

	return nil
}

// SendCustomNotification sends a custom email notification
func (s *NotificationService) SendCustomNotification(to []string, subject, message string) error {
	params := &resend.SendEmailRequest{
		From:    fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromEmail),
		To:      to,
		Subject: subject,
		Html:    message,
	}

	_, err := s.client.Emails.Send(params)
	if err != nil {
		log.Printf("Failed to send custom notification: %v", err)
		return err
	}

	return nil
}

// GetNotifications retrieves notifications for a user
func (s *NotificationService) GetNotifications(userID uint, page, limit int) ([]models.Notification, int64, error) {
	var notifications []models.Notification
	var total int64

	query := s.db.Model(&models.Notification{}).Where("user_id = ? OR user_id = 0", userID)

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&notifications).Error; err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// MarkAsRead marks a notification as read
func (s *NotificationService) MarkAsRead(notificationID uint, userID uint) error {
	return s.db.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Update("is_read", true).Error
}

// getLowStockTemplate returns the email template for low stock alerts
func (s *NotificationService) getLowStockTemplate(item *models.InventoryItem) EmailTemplate {
	subject := fmt.Sprintf("Low Stock Alert: %s", item.Name)

	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #f8f9fa; padding: 20px; border-radius: 5px; }
				.content { padding: 20px 0; }
				.alert { background-color: #fff3cd; border: 1px solid #ffeaa7; padding: 15px; border-radius: 5px; }
				.item-details { background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin: 15px 0; }
				.footer { margin-top: 30px; padding-top: 20px; border-top: 1px solid #dee2e6; color: #6c757d; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header">
					<h2>Low Stock Alert</h2>
				</div>
				<div class="content">
					<div class="alert">
						<strong>Warning:</strong> The following item is running low on stock and may need to be reordered.
					</div>
					<div class="item-details">
						<h3>%s</h3>
						<p><strong>SKU:</strong> %s</p>
						<p><strong>Current Quantity:</strong> %d</p>
						<p><strong>Reorder Threshold:</strong> %d</p>
						<p><strong>Supplier:</strong> %s</p>
						<p><strong>Warehouse:</strong> %s</p>
					</div>
					<p>Please review your inventory and consider placing a reorder if necessary.</p>
				</div>
				<div class="footer">
					<p>This is an automated notification from the Inventory Management System.</p>
				</div>
			</div>
		</body>
		</html>
	`, item.Name, item.SKU, item.Quantity, item.ReorderThreshold, item.Supplier.Name, item.Warehouse.Name)

	return EmailTemplate{
		Subject: subject,
		Body:    body,
	}
}

// getOrderFulfillmentTemplate returns the email template for order fulfillment alerts
func (s *NotificationService) getOrderFulfillmentTemplate(orderID uint, reason string) EmailTemplate {
	subject := fmt.Sprintf("Order Fulfillment Issue: Order #%d", orderID)

	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #f8f9fa; padding: 20px; border-radius: 5px; }
				.content { padding: 20px 0; }
				.alert { background-color: #f8d7da; border: 1px solid #f5c6cb; padding: 15px; border-radius: 5px; }
				.footer { margin-top: 30px; padding-top: 20px; border-top: 1px solid #dee2e6; color: #6c757d; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header">
					<h2>Order Fulfillment Issue</h2>
				</div>
				<div class="content">
					<div class="alert">
						<strong>Error:</strong> Order #%d could not be fulfilled.
					</div>
					<p><strong>Reason:</strong> %s</p>
					<p>Please review the order and inventory levels to resolve this issue.</p>
				</div>
				<div class="footer">
					<p>This is an automated notification from the Inventory Management System.</p>
				</div>
			</div>
		</body>
		</html>
	`, orderID, reason)

	return EmailTemplate{
		Subject: subject,
		Body:    body,
	}
}

// getStockDiscrepancyTemplate returns the email template for stock discrepancy alerts
func (s *NotificationService) getStockDiscrepancyTemplate(item *models.InventoryItem, expected, actual int) EmailTemplate {
	subject := fmt.Sprintf("Stock Discrepancy Alert: %s", item.Name)

	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #f8f9fa; padding: 20px; border-radius: 5px; }
				.content { padding: 20px 0; }
				.alert { background-color: #f8d7da; border: 1px solid #f5c6cb; padding: 15px; border-radius: 5px; }
				.item-details { background-color: #f8f9fa; padding: 15px; border-radius: 5px; margin: 15px 0; }
				.footer { margin-top: 30px; padding-top: 20px; border-top: 1px solid #dee2e6; color: #6c757d; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header">
					<h2>Stock Discrepancy Alert</h2>
				</div>
				<div class="content">
					<div class="alert">
						<strong>Warning:</strong> A stock discrepancy has been detected during inventory audit.
					</div>
					<div class="item-details">
						<h3>%s</h3>
						<p><strong>SKU:</strong> %s</p>
						<p><strong>Expected Quantity:</strong> %d</p>
						<p><strong>Actual Quantity:</strong> %d</p>
						<p><strong>Difference:</strong> %d</p>
					</div>
					<p>Please investigate this discrepancy and update the inventory records accordingly.</p>
				</div>
				<div class="footer">
					<p>This is an automated notification from the Inventory Management System.</p>
				</div>
			</div>
		</body>
		</html>
	`, item.Name, item.SKU, expected, actual, actual-expected)

	return EmailTemplate{
		Subject: subject,
		Body:    body,
	}
}
