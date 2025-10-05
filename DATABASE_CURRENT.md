# Current Database Schema

This document describes the current database schema for the Inventory Management System.

## Overview
The system uses PostgreSQL with GORM ORM. All tables use soft deletes with `deleted_at` fields.

## Tables

### users
User accounts and authentication information.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| email | VARCHAR(255) | UNIQUE, NOT NULL | User email address |
| username | VARCHAR(50) | UNIQUE, NOT NULL | Unique username |
| first_name | VARCHAR(50) | NOT NULL | User's first name |
| last_name | VARCHAR(50) | NOT NULL | User's last name |
| password | VARCHAR(255) | NOT NULL | Hashed password |
| is_active | BOOLEAN | DEFAULT true | Account status |
| last_login | TIMESTAMP | NULL | Last login timestamp |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### roles
User roles for access control.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(50) | UNIQUE, NOT NULL | Role name (admin, manager, sales) |
| description | VARCHAR(255) | NULL | Role description |
| is_active | BOOLEAN | DEFAULT true | Role status |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### permissions
Individual permissions that can be assigned to roles.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(100) | UNIQUE, NOT NULL | Permission name |
| resource | VARCHAR(50) | NOT NULL | Resource (inventory, orders, users) |
| action | VARCHAR(50) | NOT NULL | Action (create, read, update, delete) |
| description | VARCHAR(255) | NULL | Permission description |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### user_roles
Many-to-many relationship between users and roles.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| user_id | INTEGER | PRIMARY KEY, FK -> users.id | User ID |
| role_id | INTEGER | PRIMARY KEY, FK -> roles.id | Role ID |
| created_at | TIMESTAMP | NOT NULL | Assignment timestamp |

### role_permissions
Many-to-many relationship between roles and permissions.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| role_id | INTEGER | PRIMARY KEY, FK -> roles.id | Role ID |
| permission_id | INTEGER | PRIMARY KEY, FK -> permissions.id | Permission ID |
| created_at | TIMESTAMP | NOT NULL | Assignment timestamp |

### inventory_items
Core inventory items table.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| sku | VARCHAR(50) | UNIQUE, NOT NULL | Stock Keeping Unit |
| name | VARCHAR(255) | NOT NULL | Item name |
| description | TEXT | NULL | Item description |
| quantity | INTEGER | DEFAULT 0 | Current stock quantity |
| reorder_threshold | INTEGER | DEFAULT 10 | Low stock threshold |
| unit_price | DECIMAL(10,2) | DEFAULT 0 | Selling price |
| cost_price | DECIMAL(10,2) | DEFAULT 0 | Purchase cost |
| category | VARCHAR(100) | NULL | Item category |
| brand | VARCHAR(100) | NULL | Item brand |
| barcode | VARCHAR(255) | UNIQUE | Barcode value |
| image_url | VARCHAR(500) | NULL | Product image URL |
| is_active | BOOLEAN | DEFAULT true | Item status |
| supplier_id | INTEGER | FK -> suppliers.id | Supplier reference |
| warehouse_id | INTEGER | FK -> warehouses.id | Warehouse reference |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### suppliers
Supplier information.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(255) | NOT NULL | Supplier name |
| contact_name | VARCHAR(255) | NULL | Contact person |
| email | VARCHAR(255) | NULL | Contact email |
| phone | VARCHAR(20) | NULL | Contact phone |
| address | TEXT | NULL | Supplier address |
| city | VARCHAR(100) | NULL | City |
| state | VARCHAR(100) | NULL | State/Province |
| country | VARCHAR(100) | NULL | Country |
| postal_code | VARCHAR(20) | NULL | Postal code |
| is_active | BOOLEAN | DEFAULT true | Supplier status |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### warehouses
Warehouse/location information.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| name | VARCHAR(255) | NOT NULL | Warehouse name |
| code | VARCHAR(20) | UNIQUE, NOT NULL | Warehouse code |
| address | TEXT | NULL | Warehouse address |
| city | VARCHAR(100) | NULL | City |
| state | VARCHAR(100) | NULL | State/Province |
| country | VARCHAR(100) | NULL | Country |
| postal_code | VARCHAR(20) | NULL | Postal code |
| is_active | BOOLEAN | DEFAULT true | Warehouse status |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### stock_movements
Stock movement history and adjustments.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| item_id | INTEGER | NOT NULL, FK -> inventory_items.id | Item reference |
| user_id | INTEGER | NOT NULL, FK -> users.id | User who made change |
| type | VARCHAR(20) | NOT NULL | Movement type (in, out, adjustment, transfer) |
| quantity | INTEGER | NOT NULL | Quantity changed |
| reason | VARCHAR(500) | NULL | Reason for movement |
| reference | VARCHAR(100) | NULL | Reference number/document |
| notes | TEXT | NULL | Additional notes |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### audit_logs
Comprehensive audit trail for all system actions.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| user_id | INTEGER | NOT NULL, FK -> users.id | User who performed action |
| item_id | INTEGER | NULL, FK -> inventory_items.id | Related item (if applicable) |
| action | VARCHAR(50) | NOT NULL | Action performed |
| details | VARCHAR(1000) | NULL | Action details |
| ip_address | VARCHAR(45) | NULL | Client IP address |
| user_agent | VARCHAR(500) | NULL | Client user agent |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

### notifications
User notifications and alerts.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique identifier |
| user_id | INTEGER | NOT NULL, FK -> users.id | Target user |
| title | VARCHAR(255) | NOT NULL | Notification title |
| message | VARCHAR(1000) | NOT NULL | Notification message |
| type | VARCHAR(20) | NOT NULL | Type (info, warning, error, success) |
| is_read | BOOLEAN | DEFAULT false | Read status |
| created_at | TIMESTAMP | NOT NULL | Record creation time |
| updated_at | TIMESTAMP | NOT NULL | Record update time |
| deleted_at | TIMESTAMP | NULL | Soft delete timestamp |

## Indexes
- users: email, username, deleted_at
- roles: name, deleted_at
- permissions: name, deleted_at
- inventory_items: sku, barcode, category, brand, supplier_id, warehouse_id, deleted_at
- suppliers: name, deleted_at
- warehouses: code, deleted_at
- stock_movements: item_id, user_id, type, created_at, deleted_at
- audit_logs: user_id, item_id, action, created_at, deleted_at
- notifications: user_id, is_read, created_at, deleted_at

## Relationships
- users -> roles (many-to-many via user_roles)
- roles -> permissions (many-to-many via role_permissions)
- inventory_items -> suppliers (many-to-one)
- inventory_items -> warehouses (many-to-one)
- stock_movements -> inventory_items (many-to-one)
- stock_movements -> users (many-to-one)
- audit_logs -> users (many-to-one)
- audit_logs -> inventory_items (many-to-one)
- notifications -> users (many-to-one)

## Current Limitations
- No order management system
- No customer management
- No advanced reporting capabilities
- No multi-warehouse transfers
- No barcode/RFID integration
- No financial reporting
- No external system integrations
