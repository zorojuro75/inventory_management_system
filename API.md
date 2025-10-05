# Inventory Management System API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
All protected endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

## Response Format
All API responses follow this format:
```json
{
  "data": <response_data>,
  "message": "Success message (optional)",
  "error": "Error message (optional)"
}
```

## Pagination
List endpoints support pagination with these query parameters:
- `page` (integer): Page number (default: 1)
- `limit` (integer): Items per page (default: 10, max: 100)

Paginated responses include:
```json
{
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 100,
    "total_pages": 10,
    "has_next": true,
    "has_prev": false
  }
}
```

---

## Authentication Endpoints

### POST /auth/login
Login with email and password.

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "data": {
    "user": {
      "id": 1,
      "email": "user@example.com",
      "username": "johndoe",
      "first_name": "John",
      "last_name": "Doe",
      "is_active": true,
      "roles": [...]
    },
    "access_token": "jwt-token",
    "refresh_token": "refresh-token",
    "expires_at": "2024-01-01T12:00:00Z"
  }
}
```

### POST /auth/register
Register a new user account.

**Request Body:**
```json
{
  "email": "user@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "password": "password123"
}
```

**Response:**
```json
{
  "data": {
    "user": {...},
    "access_token": "jwt-token",
    "refresh_token": "refresh-token",
    "expires_at": "2024-01-01T12:00:00Z"
  }
}
```

### POST /auth/refresh
Refresh access token using refresh token.

**Request Body:**
```json
{
  "refresh_token": "refresh-token"
}
```

**Response:**
```json
{
  "data": {
    "user": {...},
    "access_token": "new-jwt-token",
    "refresh_token": "new-refresh-token",
    "expires_at": "2024-01-01T12:00:00Z"
  }
}
```

### POST /auth/logout
Logout user (client-side token removal).

**Response:**
```json
{
  "message": "Logged out successfully"
}
```

---

## Inventory Endpoints

### GET /inventory
Get list of inventory items with pagination and filtering.

**Query Parameters:**
- `page` (integer): Page number
- `limit` (integer): Items per page
- `search` (string): Search term for name, SKU, or description
- `category` (string): Filter by category
- `brand` (string): Filter by brand
- `low_stock` (boolean): Show only low stock items

**Response:**
```json
{
  "data": {
    "items": [
      {
        "id": 1,
        "sku": "SKU-001",
        "name": "iPhone 15 Pro",
        "description": "Latest iPhone model",
        "quantity": 50,
        "reorder_threshold": 10,
        "unit_price": 999.99,
        "cost_price": 800.00,
        "category": "Electronics",
        "brand": "Apple",
        "barcode": "123456789012",
        "image_url": "https://example.com/image.jpg",
        "is_active": true,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z",
        "supplier": {
          "id": 1,
          "name": "Apple Inc."
        },
        "warehouse": {
          "id": 1,
          "name": "Main Warehouse",
          "code": "MAIN"
        },
        "low_stock": false
      }
    ],
    "pagination": {...}
  }
}
```

### POST /inventory
Create a new inventory item.

**Request Body:**
```json
{
  "sku": "SKU-001",
  "name": "iPhone 15 Pro",
  "description": "Latest iPhone model",
  "quantity": 50,
  "reorder_threshold": 10,
  "unit_price": 999.99,
  "cost_price": 800.00,
  "category": "Electronics",
  "brand": "Apple",
  "barcode": "123456789012",
  "image_url": "https://example.com/image.jpg",
  "supplier_id": 1,
  "warehouse_id": 1
}
```

**Response:**
```json
{
  "data": {
    "id": 1,
    "sku": "SKU-001",
    "name": "iPhone 15 Pro",
    ...
    "low_stock": false
  }
}
```

### GET /inventory/:id
Get a specific inventory item.

**Response:**
```json
{
  "data": {
    "id": 1,
    "sku": "SKU-001",
    "name": "iPhone 15 Pro",
    ...
    "low_stock": false
  }
}
```

### PUT /inventory/:id
Update an inventory item.

**Request Body:**
```json
{
  "name": "iPhone 15 Pro Max",
  "description": "Updated description",
  "unit_price": 1099.99,
  "is_active": true
}
```

**Response:**
```json
{
  "data": {
    "id": 1,
    "sku": "SKU-001",
    "name": "iPhone 15 Pro Max",
    ...
    "low_stock": false
  }
}
```

### DELETE /inventory/:id
Delete an inventory item (soft delete).

**Response:**
```json
{
  "message": "Item deleted successfully"
}
```

### POST /inventory/:id/stock
Update stock quantity for an item.

**Request Body:**
```json
{
  "type": "in",
  "quantity": 10,
  "reason": "New shipment received",
  "reference": "PO-12345",
  "notes": "Additional notes"
}
```

**Valid types:**
- `in`: Stock in
- `out`: Stock out
- `adjustment`: Stock adjustment
- `transfer`: Stock transfer

**Response:**
```json
{
  "data": {
    "id": 1,
    "sku": "SKU-001",
    "name": "iPhone 15 Pro",
    "quantity": 60,
    ...
    "low_stock": false
  }
}
```

### GET /inventory/:id/audit
Get audit logs for an inventory item.

**Query Parameters:**
- `page` (integer): Page number
- `limit` (integer): Items per page

**Response:**
```json
{
  "data": {
    "logs": [
      {
        "id": 1,
        "user_id": 1,
        "item_id": 1,
        "action": "CREATE_ITEM",
        "details": "Created item: iPhone 15 Pro (SKU-001)",
        "ip_address": "192.168.1.1",
        "user_agent": "Mozilla/5.0...",
        "created_at": "2024-01-01T00:00:00Z",
        "user": {
          "id": 1,
          "username": "johndoe",
          "first_name": "John",
          "last_name": "Doe"
        }
      }
    ],
    "pagination": {...}
  }
}
```

---

## File Upload Endpoints

### POST /files/upload
Upload a file to S3-compatible storage.

**Request Body:**
- `file` (file): File to upload
- `folder` (string): Folder name (optional, default: "uploads")

**Response:**
```json
{
  "data": {
    "url": "https://bucket.s3.amazonaws.com/uploads/file.jpg",
    "key": "uploads/1234567890_file.jpg",
    "size": 1024000,
    "mime_type": "image/jpeg"
  }
}
```

### DELETE /files/:id
Delete a file from storage.

**Response:**
```json
{
  "message": "File deleted successfully"
}
```

---

## Notification Endpoints

### GET /notifications
Get notifications for the current user.

**Query Parameters:**
- `page` (integer): Page number
- `limit` (integer): Items per page

**Response:**
```json
{
  "data": {
    "notifications": [
      {
        "id": 1,
        "user_id": 1,
        "title": "Low Stock Alert",
        "message": "Item iPhone 15 Pro is running low. Current quantity: 5, Reorder threshold: 10",
        "type": "warning",
        "is_read": false,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "pagination": {...}
  }
}
```

### POST /notifications/send
Send a custom notification.

**Request Body:**
```json
{
  "user_ids": [1, 2, 3],
  "title": "System Maintenance",
  "message": "The system will be down for maintenance from 2-4 AM",
  "type": "info"
}
```

**Response:**
```json
{
  "message": "Notifications sent successfully"
}
```

---

## Error Responses

### 400 Bad Request
```json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "email",
      "tag": "email",
      "value": "invalid-email",
      "message": "email must be a valid email address"
    }
  ]
}
```

### 401 Unauthorized
```json
{
  "error": "Invalid or expired token"
}
```

### 403 Forbidden
```json
{
  "error": "Insufficient permissions"
}
```

### 404 Not Found
```json
{
  "error": "Item not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal server error"
}
```

---

## WebSocket Events

### Connection
Connect to WebSocket at: `ws://localhost:8080`

### Events

#### inventory:item_created
Emitted when a new inventory item is created.
```json
{
  "id": 1,
  "sku": "SKU-001",
  "name": "iPhone 15 Pro",
  "created_by": "johndoe"
}
```

#### inventory:item_updated
Emitted when an inventory item is updated.
```json
{
  "id": 1,
  "sku": "SKU-001",
  "name": "iPhone 15 Pro Max",
  "updated_by": "johndoe"
}
```

#### inventory:item_deleted
Emitted when an inventory item is deleted.
```json
{
  "id": 1,
  "sku": "SKU-001",
  "deleted_by": "johndoe"
}
```

#### inventory:stock_updated
Emitted when stock quantity is updated.
```json
{
  "item_id": 1,
  "sku": "SKU-001",
  "old_quantity": 50,
  "new_quantity": 60,
  "change": 10,
  "type": "in",
  "updated_by": "johndoe"
}
```

#### inventory:low_stock_alert
Emitted when an item reaches low stock threshold.
```json
{
  "item_id": 1,
  "sku": "SKU-001",
  "name": "iPhone 15 Pro",
  "quantity": 5,
  "reorder_threshold": 10
}
```

#### notification:new
Emitted when a new notification is created.
```json
{
  "id": 1,
  "user_id": 1,
  "title": "Low Stock Alert",
  "message": "Item iPhone 15 Pro is running low",
  "type": "warning"
}
```

---

## Rate Limiting

API endpoints are rate limited to 20 requests per minute per IP address. When the limit is exceeded, a 429 Too Many Requests response is returned:

```json
{
  "error": "Rate limit exceeded"
}
```

---

---

## Planned APIs (Not Yet Implemented)

### Order Management APIs

#### POST /orders
Create new sales/purchase orders.
**Status:** Not Implemented

#### GET /orders
List orders with filtering (status, date range, customer).
**Status:** Not Implemented

#### PUT /orders/{id}
Update order status/details.
**Status:** Not Implemented

#### POST /orders/{id}/fulfill
Process order fulfillment (reduce inventory).
**Status:** Not Implemented

#### GET /orders/{id}/items
Get order items with current stock status.
**Status:** Not Implemented

### Customer Management APIs

#### POST /customers
Create customer profiles.
**Status:** Not Implemented

#### GET /customers
List customers with search/filtering.
**Status:** Not Implemented

#### GET /customers/{id}/orders
Get customer's order history.
**Status:** Not Implemented

#### PUT /customers/{id}/credit
Manage customer credit limits.
**Status:** Not Implemented

### Supplier Management APIs

#### POST /suppliers
Add new suppliers.
**Status:** Not Implemented

#### GET /suppliers/{id}/performance
Supplier performance metrics.
**Status:** Not Implemented

#### POST /suppliers/{id}/orders
Place purchase orders to suppliers.
**Status:** Not Implemented

#### GET /suppliers/{id}/items
Items supplied by this supplier.
**Status:** Not Implemented

### Reporting & Analytics APIs

#### GET /reports/inventory-turnover
Stock turnover rates.
**Status:** Not Implemented

#### GET /reports/profit-margins
Profit margin analysis by item/category.
**Status:** Not Implemented

#### GET /reports/sales-trends
Sales trends over time.
**Status:** Not Implemented

#### GET /reports/low-stock-alerts
Comprehensive low stock dashboard.
**Status:** Not Implemented

### Warehouse Management APIs

#### POST /warehouses/{id}/transfer
Transfer items between warehouses.
**Status:** Not Implemented

#### GET /warehouses/{id}/inventory
Warehouse-specific inventory.
**Status:** Not Implemented

#### POST /warehouses/{id}/audit
Initiate stock audit process.
**Status:** Not Implemented

#### GET /warehouses/{id}/audit/{auditId}
Audit results and discrepancies.
**Status:** Not Implemented

### Financial Integration APIs

#### GET /financial/inventory-valuation
Current inventory value.
**Status:** Not Implemented

#### POST /financial/cost-of-goods-sold
COGS calculations.
**Status:** Not Implemented

#### GET /financial/profit-loss
P&L reports by period.
**Status:** Not Implemented

### Alert & Notification APIs

#### POST /alerts/thresholds
Set custom alert thresholds.
**Status:** Not Implemented

#### GET /alerts/active
Currently active alerts.
**Status:** Not Implemented

#### POST /alerts/{id}/acknowledge
Acknowledge alerts.
**Status:** Not Implemented

### Barcode & RFID Integration APIs

#### POST /barcodes/scan
Process barcode scans for inventory updates.
**Status:** Not Implemented

#### GET /barcodes/{code}
Lookup item by barcode.
**Status:** Not Implemented

#### POST /barcodes/generate
Generate barcodes for new items.
**Status:** Not Implemented

### Dashboard & KPI APIs

#### GET /dashboard/kpis
Key performance indicators.
**Status:** Not Implemented

#### GET /dashboard/charts/inventory-levels
Inventory level charts.
**Status:** Not Implemented

#### GET /dashboard/charts/sales-performance
Sales performance metrics.
**Status:** Not Implemented

### Integration APIs

#### POST /integrations/quickbooks/sync
Sync with QuickBooks.
**Status:** Not Implemented

#### POST /integrations/shopify/orders
Import Shopify orders.
**Status:** Not Implemented

#### GET /integrations/erp/status
ERP integration status.
**Status:** Not Implemented

---

## Implementation Priority

### High Priority (Core Business Functionality)
1. Order Management APIs
2. Customer Management APIs
3. Supplier Management APIs
4. Reporting & Analytics APIs

### Medium Priority (Operational Efficiency)
1. Warehouse Management APIs
2. Alert & Notification APIs
3. Barcode Integration APIs
4. Dashboard & KPI APIs

### Low Priority (Advanced Features)
1. Financial Integration APIs
2. External Integration APIs

---

## Security

- All API endpoints use HTTPS in production
- JWT tokens expire after 1 hour by default
- Refresh tokens expire after 30 days
- Passwords are hashed using bcrypt
- Input validation is performed on all endpoints
- SQL injection protection via GORM
- CORS is configured for frontend domain
