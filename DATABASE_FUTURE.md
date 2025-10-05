# Future Database Schema

This document describes the proposed database schema extensions for the enhanced Inventory Management System.

## New Tables Required

### customers
Customer information for order management and CRM.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| customer_number | VARCHAR(20) | UNIQUE, NOT NULL | Auto-generated customer number |
| company_name | VARCHAR(255) | NULL | Company name (for B2B) |
| first_name | VARCHAR(100) | NULL | Contact first name |
| last_name | VARCHAR(100) | NULL | Contact last name |
| email | VARCHAR(255) | NOT NULL | Primary email |
| phone | VARCHAR(20) | NULL | Primary phone |
| mobile | VARCHAR(20) | NULL | Mobile phone |
| billing_address | TEXT | NULL | Billing address |
| shipping_address | TEXT | NULL | Default shipping address |
| city | VARCHAR(100) | NULL | City |
| state | VARCHAR(100) | NULL | State/Province |
| country | VARCHAR(100) | NULL | Country |
| postal_code | VARCHAR(20) | NULL | Postal code |
| tax_id | VARCHAR(50) | NULL | Tax ID/VAT number |
| credit_limit | DECIMAL(12,2) | DEFAULT 0 | Credit limit |
| current_balance | DECIMAL(12,2) | DEFAULT 0 | Current outstanding balance |
| payment_terms | VARCHAR(50) | DEFAULT 'net_30' | Payment terms |
| is_active | BOOLEAN | DEFAULT true | Customer status |
| created_by | INTEGER | FK -> users.id | User who created customer |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### orders
Sales and purchase orders.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| order_number | VARCHAR(20) | UNIQUE, NOT NULL | Auto-generated order number |
| order_type | VARCHAR(20) | NOT NULL | Type: sales, purchase, transfer |
| status | VARCHAR(20) | NOT NULL | Status: draft, pending, confirmed, processing, shipped, delivered, cancelled |
| customer_id | INTEGER | NULL, FK -> customers.id | Customer (for sales orders) |
| supplier_id | INTEGER | NULL, FK -> suppliers.id | Supplier (for purchase orders) |
| from_warehouse_id | INTEGER | NULL, FK -> warehouses.id | Source warehouse |
| to_warehouse_id | INTEGER | NULL, FK -> warehouses.id | Destination warehouse |
| subtotal | DECIMAL(12,2) | DEFAULT 0 | Order subtotal |
| tax_amount | DECIMAL(12,2) | DEFAULT 0 | Tax amount |
| discount_amount | DECIMAL(12,2) | DEFAULT 0 | Discount amount |
| shipping_amount | DECIMAL(12,2) | DEFAULT 0 | Shipping cost |
| total_amount | DECIMAL(12,2) | NOT NULL | Total order amount |
| currency | VARCHAR(3) | DEFAULT 'USD' | Currency code |
| order_date | DATE | NOT NULL | Order date |
| required_date | DATE | NULL | Required delivery date |
| shipped_date | DATE | NULL | Actual shipping date |
| notes | TEXT | NULL | Order notes |
| priority | VARCHAR(20) | DEFAULT 'normal' | Priority: low, normal, high, urgent |
| payment_status | VARCHAR(20) | DEFAULT 'pending' | Payment status |
| created_by | INTEGER | NOT NULL, FK -> users.id | User who created order |
| approved_by | INTEGER | NULL, FK -> users.id | User who approved order |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### order_items
Individual items within orders.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| order_id | INTEGER | NOT NULL, FK -> orders.id | Parent order |
| item_id | INTEGER | NOT NULL, FK -> inventory_items.id | Inventory item |
| quantity | INTEGER | NOT NULL | Ordered quantity |
| unit_price | DECIMAL(10,2) | NOT NULL | Unit price at time of order |
| discount_percent | DECIMAL(5,2) | DEFAULT 0 | Line item discount |
| discount_amount | DECIMAL(10,2) | DEFAULT 0 | Discount amount |
| tax_percent | DECIMAL(5,2) | DEFAULT 0 | Tax percentage |
| tax_amount | DECIMAL(10,2) | DEFAULT 0 | Tax amount |
| total_price | DECIMAL(10,2) | NOT NULL | Line total |
| notes | VARCHAR(500) | NULL | Line item notes |
| fulfilled_quantity | INTEGER | DEFAULT 0 | Quantity fulfilled |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### purchase_orders
Specialized table for supplier purchase orders (extends orders).

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| order_id | INTEGER | UNIQUE, FK -> orders.id | Reference to base order |
| supplier_id | INTEGER | NOT NULL, FK -> suppliers.id | Supplier |
| expected_delivery_date | DATE | NULL | Expected delivery date |
| actual_delivery_date | DATE | NULL | Actual delivery date |
| terms | TEXT | NULL | Purchase terms |
| shipping_method | VARCHAR(100) | NULL | Shipping method |
| tracking_number | VARCHAR(100) | NULL | Tracking number |
| received_by | INTEGER | NULL, FK -> users.id | User who received goods |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### alerts
Customizable alert system.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| alert_type | VARCHAR(50) | NOT NULL | Type: low_stock, expiring_items, order_overdue |
| name | VARCHAR(255) | NOT NULL | Alert name |
| description | TEXT | NULL | Alert description |
| conditions | JSONB | NOT NULL | Alert trigger conditions |
| is_active | BOOLEAN | DEFAULT true | Alert status |
| severity | VARCHAR(20) | DEFAULT 'medium' | Severity: low, medium, high, critical |
| notification_channels | VARCHAR(100)[] | DEFAULT '{email}' | Channels: email, sms, push |
| recipient_users | INTEGER[] | NULL | Specific user recipients |
| recipient_roles | INTEGER[] | NULL | Role-based recipients |
| cooldown_minutes | INTEGER | DEFAULT 60 | Minimum time between alerts |
| last_triggered | TIMESTAMP | NULL | Last trigger timestamp |
| created_by | INTEGER | NOT NULL, FK -> users.id | Creator |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### alert_instances
Individual alert instances/triggers.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| alert_id | INTEGER | NOT NULL, FK -> alerts.id | Parent alert |
| title | VARCHAR(255) | NOT NULL | Alert instance title |
| message | TEXT | NOT NULL | Alert message |
| data | JSONB | NULL | Additional alert data |
| status | VARCHAR(20) | DEFAULT 'active' | Status: active, acknowledged, resolved |
| acknowledged_by | INTEGER | NULL, FK -> users.id | User who acknowledged |
| acknowledged_at | TIMESTAMP | NULL | Acknowledgement timestamp |
| resolved_by | INTEGER | NULL, FK -> users.id | User who resolved |
| resolved_at | TIMESTAMP | NULL | Resolution timestamp |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### barcode_scans
Barcode scanning history and integration.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| barcode | VARCHAR(255) | NOT NULL | Scanned barcode |
| item_id | INTEGER | NULL, FK -> inventory_items.id | Matched item |
| scan_type | VARCHAR(20) | NOT NULL | Type: inbound, outbound, audit, lookup |
| quantity | INTEGER | DEFAULT 1 | Quantity scanned |
| location | VARCHAR(100) | NULL | Scan location |
| device_id | VARCHAR(100) | NULL | Scanning device ID |
| user_id | INTEGER | NOT NULL, FK -> users.id | User who scanned |
| order_id | INTEGER | NULL, FK -> orders.id | Related order |
| notes | VARCHAR(500) | NULL | Scan notes |
| created_at | TIMESTAMP | NOT NULL | Record creation time |

### warehouse_audits
Stock audit sessions.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| warehouse_id | INTEGER | NOT NULL, FK -> warehouses.id | Warehouse being audited |
| audit_number | VARCHAR(20) | UNIQUE, NOT NULL | Auto-generated audit number |
| status | VARCHAR(20) | NOT NULL | Status: planned, in_progress, completed, cancelled |
| planned_start_date | DATE | NOT NULL | Planned start date |
| actual_start_date | DATE | NULL | Actual start date |
| completed_date | DATE | NULL | Completion date |
| initiated_by | INTEGER | NOT NULL, FK -> users.id | User who initiated |
| assigned_to | INTEGER | NULL, FK -> users.id | Assigned auditor |
| total_items | INTEGER | DEFAULT 0 | Total items to audit |
| audited_items | INTEGER | DEFAULT 0 | Items audited so far |
| discrepancies_found | INTEGER | DEFAULT 0 | Number of discrepancies |
| notes | TEXT | NULL | Audit notes |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### audit_items
Individual items within an audit.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| audit_id | INTEGER | NOT NULL, FK -> warehouse_audits.id | Parent audit |
| item_id | INTEGER | NOT NULL, FK -> inventory_items.id | Item being audited |
| expected_quantity | INTEGER | NOT NULL | Expected quantity |
| actual_quantity | INTEGER | NOT NULL | Counted quantity |
| discrepancy | INTEGER | NOT NULL | Difference (actual - expected) |
| discrepancy_reason | VARCHAR(500) | NULL | Reason for discrepancy |
| audited_by | INTEGER | NOT NULL, FK -> users.id | User who audited |
| audited_at | TIMESTAMP | NOT NULL | Audit timestamp |
| notes | VARCHAR(500) | NULL | Item-specific notes |

### report_configs
Saved report configurations.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(255) | NOT NULL | Report name |
| report_type | VARCHAR(50) | NOT NULL | Type: inventory_turnover, profit_margins, etc. |
| config | JSONB | NOT NULL | Report configuration |
| is_public | BOOLEAN | DEFAULT false | Public availability |
| created_by | INTEGER | NOT NULL, FK -> users.id | Creator |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### integration_logs
External system integration logs.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| integration_type | VARCHAR(50) | NOT NULL | Type: quickbooks, shopify, erp |
| direction | VARCHAR(20) | NOT NULL | Direction: inbound, outbound |
| status | VARCHAR(20) | NOT NULL | Status: success, error, pending |
| external_id | VARCHAR(255) | NULL | External system reference |
| internal_id | VARCHAR(255) | NULL | Internal reference |
| data | JSONB | NULL | Integration data |
| error_message | TEXT | NULL | Error details |
| processed_at | TIMESTAMP | NULL | Processing timestamp |
| created_at | TIMESTAMP | NOT NULL | Record creation time |

## Enhanced Existing Tables

### users (additions)
| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| mfa_secret | VARCHAR(255) | NULL | TOTP secret for MFA |
| mfa_enabled | BOOLEAN | DEFAULT false | MFA status |
| backup_codes | TEXT[] | NULL | MFA backup codes |
| notification_preferences | JSONB | NULL | User notification settings |
| last_activity | TIMESTAMP | NULL | Last user activity |

### inventory_items (additions)
| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| expiry_date | DATE | NULL | Expiry date for perishable items |
| batch_number | VARCHAR(100) | NULL | Manufacturing batch |
| serial_numbers | TEXT[] | NULL | Individual serial numbers |
| weight | DECIMAL(8,3) | NULL | Item weight |
| dimensions | JSONB | NULL | Item dimensions (L x W x H) |
| tags | VARCHAR(50)[] | NULL | Custom tags |
| seo_keywords | VARCHAR(255) | NULL | SEO keywords |

### notifications (additions)
| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| sms_sent | BOOLEAN | DEFAULT false | SMS delivery status |
| push_sent | BOOLEAN | DEFAULT false | Push notification status |
| email_sent | BOOLEAN | DEFAULT false | Email delivery status |
| delivery_attempts | INTEGER | DEFAULT 0 | Delivery attempt count |
| last_delivery_attempt | TIMESTAMP | NULL | Last delivery attempt |

## New Indexes Required
- customers: customer_number, email, company_name, created_at
- orders: order_number, order_type, status, customer_id, supplier_id, order_date, created_at
- order_items: order_id, item_id, created_at
- alerts: alert_type, is_active, last_triggered
- alert_instances: alert_id, status, created_at
- barcode_scans: barcode, item_id, scan_type, created_at
- warehouse_audits: warehouse_id, status, planned_start_date, created_at
- audit_items: audit_id, item_id
- integration_logs: integration_type, status, created_at

## Migration Strategy
1. **Phase 1**: Core business tables (customers, orders, order_items)
2. **Phase 2**: Operational tables (alerts, barcode_scans, warehouse_audits)
3. **Phase 3**: Advanced features (report_configs, integration_logs)
4. **Phase 4**: Table enhancements (add columns to existing tables)

## Data Migration Considerations
- Existing suppliers can be migrated to customers if needed
- Historical stock movements may need to be linked to orders
- Audit logs should be preserved and enhanced
- User roles may need expansion for new permissions
