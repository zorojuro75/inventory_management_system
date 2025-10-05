# Inventory Management System

A world-class inventory management system built with Go (Echo framework) and Next.js, featuring real-time updates, role-based access control, and comprehensive reporting.

## 🚀 Features

### Backend (Go)
- **RESTful API** with Echo framework
- **Authentication & Authorization** with Better Auth and Casbin RBAC
- **Database** with MySQL and GORM
- **File Storage** with S3-compatible storage
- **Email Notifications** with Resend
- **Real-time Updates** with WebSocket
- **Validation** with go-playground/validator
- **Monitoring** with Sentry and Datadog

### Frontend (Next.js)
- **Modern UI** with shadcn/ui and Tailwind CSS
- **TypeScript** for type safety
- **Real-time Updates** with Socket.io
- **Form Validation** with Zod and React Hook Form
- **State Management** with TanStack Query
- **Responsive Design** for all devices

### Core Features
- **Inventory Management** - CRUD operations for items, suppliers, warehouses
- **Stock Tracking** - Real-time stock levels and movements
- **Low Stock Alerts** - Automated notifications when stock is low
- **User Management** - Role-based access control (Admin, Warehouse Staff, Sales)
- **Audit Logging** - Complete audit trail of all changes
- **Reporting** - Stock turnover, valuation, supplier performance
- **File Uploads** - Product images and documents
- **Real-time Updates** - Live updates across all connected clients

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │    │   Backend       │    │   Database      │
│   (Next.js)     │◄──►│   (Go/Echo)     │◄──►│   (MySQL)       │
│                 │    │                 │    │                 │
│ • React         │    │ • Echo API      │    │ • GORM          │
│ • TypeScript    │    │ • Better Auth   │    │ • Migrations    │
│ • Tailwind CSS  │    │ • Casbin RBAC   │    │ • Relationships │
│ • Socket.io     │    │ • WebSocket     │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   File Storage  │    │   Notifications │    │   Monitoring    │
│   (S3/MinIO)    │    │   (Resend)      │    │   (Sentry/DD)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🛠️ Tech Stack

### Backend
- **Go 1.21+** - Programming language
- **Echo v4** - Web framework
- **GORM** - ORM for database operations
- **MySQL** - Primary database
- **Better Auth** - Authentication system
- **Casbin** - Role-based access control
- **MinIO/S3** - File storage
- **Resend** - Email service
- **Socket.io** - WebSocket server
- **go-playground/validator** - Input validation

### Frontend
- **Next.js 14** - React framework
- **TypeScript** - Type safety
- **Tailwind CSS** - Styling
- **shadcn/ui** - UI components
- **TanStack Query** - Data fetching
- **React Hook Form** - Form management
- **Zod** - Schema validation
- **Socket.io Client** - WebSocket client

### Infrastructure
- **MySQL** - Database
- **MinIO/S3** - File storage
- **Resend** - Email service
- **Sentry** - Error tracking
- **Datadog** - Performance monitoring

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- MinIO (for S3-compatible storage)

### Backend Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd inventory-management-system
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure environment**
   ```bash
   cp config.yaml.example config.yaml
   # Edit config.yaml with your settings
   ```

4. **Set up database**
   ```bash
   # Create MySQL database
   mysql -u root -p
   CREATE DATABASE inventory_management;
   ```

5. **Run migrations and seed data**
   ```bash
   go run main.go
   # The application will auto-migrate and seed initial data
   ```

6. **Start the server**
   ```bash
   go run main.go
   ```

### Frontend Setup

1. **Navigate to frontend directory**
   ```bash
   cd frontend
   ```

2. **Install dependencies**
   ```bash
   npm install
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env.local
   # Edit .env.local with your settings
   ```

4. **Start development server**
   ```bash
   npm run dev
   ```

5. **Open in browser**
   ```
   http://localhost:3000
   ```

## 📁 Project Structure

```
inventory-management-system/
├── backend/
│   ├── internal/
│   │   ├── config/          # Configuration management
│   │   ├── database/        # Database connection and migrations
│   │   ├── handlers/        # HTTP handlers
│   │   ├── middleware/      # Custom middleware
│   │   ├── models/          # Data models
│   │   └── services/        # Business logic
│   ├── main.go             # Application entry point
│   ├── go.mod              # Go dependencies
│   └── config.yaml         # Configuration file
├── frontend/
│   ├── src/
│   │   ├── app/            # Next.js app directory
│   │   ├── components/     # React components
│   │   ├── lib/            # Utilities and API client
│   │   └── hooks/          # Custom React hooks
│   ├── package.json        # Node.js dependencies
│   └── next.config.js      # Next.js configuration
└── README.md
```

## 🔧 Configuration

### Backend Configuration (config.yaml)

```yaml
server:
  port: "8080"
  host: "localhost"

database:
  host: "localhost"
  port: "3306"
  user: "root"
  password: "your_password"
  dbname: "inventory_management"

auth:
  jwt_secret: "your-super-secret-jwt-key"
  jwt_expiration: 3600
  refresh_secret: "your-super-secret-refresh-key"

s3:
  endpoint: "localhost:9000"
  access_key_id: "minioadmin"
  secret_access_key: "minioadmin"
  bucket_name: "inventory-management"

email:
  api_key: "your-resend-api-key"
  from_email: "noreply@yourcompany.com"
```

### Frontend Configuration (.env.local)

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_WS_URL=ws://localhost:8080
NEXTAUTH_URL=http://localhost:3000
NEXTAUTH_SECRET=your-nextauth-secret
```

## 🔐 Authentication & Authorization

### User Roles

1. **Admin** - Full system access
   - Manage inventory, users, reports
   - All CRUD operations
   - System configuration

2. **Warehouse Staff** - Inventory management
   - Manage stock quantities
   - Physical audits
   - Stock movements

3. **Sales** - Read-only inventory access
   - View inventory levels
   - Create orders
   - Generate reports

### API Endpoints

#### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/refresh` - Refresh token
- `POST /api/v1/auth/logout` - User logout

#### Inventory
- `GET /api/v1/inventory` - List items (with pagination/filtering)
- `POST /api/v1/inventory` - Create item
- `GET /api/v1/inventory/:id` - Get item
- `PUT /api/v1/inventory/:id` - Update item
- `DELETE /api/v1/inventory/:id` - Delete item
- `POST /api/v1/inventory/:id/stock` - Update stock

#### Files
- `POST /api/v1/files/upload` - Upload file
- `DELETE /api/v1/files/:id` - Delete file

#### Notifications
- `GET /api/v1/notifications` - List notifications
- `POST /api/v1/notifications/send` - Send notification

## 🔄 Real-time Updates

The system uses WebSocket for real-time updates:

- **Inventory Changes** - Live updates when items are created/updated/deleted
- **Stock Movements** - Real-time stock level updates
- **Low Stock Alerts** - Immediate notifications
- **Notifications** - Live notification delivery

## 📊 Monitoring & Analytics

### Error Tracking (Sentry)
- Automatic error capture
- Performance monitoring
- Release tracking

### Performance Monitoring (Datadog)
- Application metrics
- Database performance
- API response times

### Analytics
- User activity tracking
- Inventory turnover rates
- System usage metrics

## 🧪 Testing

### Backend Testing
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./internal/services
```

### Frontend Testing
```bash
# Run tests
npm test

# Run tests with coverage
npm run test:coverage

# Run E2E tests
npm run test:e2e
```

## 🚀 Deployment

### Docker Deployment

1. **Build backend image**
   ```bash
   docker build -t inventory-backend -f Dockerfile.backend .
   ```

2. **Build frontend image**
   ```bash
   docker build -t inventory-frontend -f Dockerfile.frontend .
   ```

3. **Run with docker-compose**
   ```bash
   docker-compose up -d
   ```

### Production Considerations

- Use environment variables for sensitive configuration
- Set up proper SSL certificates
- Configure database backups
- Set up monitoring and alerting
- Use a reverse proxy (nginx)
- Configure log aggregation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

For support, email support@yourcompany.com or create an issue in the repository.

## 🙏 Acknowledgments

- [Echo](https://echo.labstack.com/) - Go web framework
- [Next.js](https://nextjs.org/) - React framework
- [shadcn/ui](https://ui.shadcn.com/) - UI components
- [Tailwind CSS](https://tailwindcss.com/) - CSS framework
