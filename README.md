# E-Commerce Full-Stack Platform

A modern, scalable e-commerce platform built with Go microservices backend and React frontend.

## 🏗️ Architecture Overview

### Backend (Go Microservices)
- **User Service** - Authentication, user management, profiles
- **Product Service** - Product catalog, categories, inventory
- **Cart Service** - Shopping cart management
- **Order Service** - Order processing and management
- **Payment Service** - Payment gateway integration
- **Notification Service** - Email/SMS notifications
- **API Gateway** - Central routing and authentication
- **Service Discovery** - Consul-based service registration

### Frontend (React + TypeScript)
- **Modern UI/UX** - Responsive design with Material-UI
- **State Management** - Redux Toolkit for global state
- **Real-time Updates** - WebSocket integration
- **Progressive Web App** - Offline capabilities

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- Node.js 18+
- Docker and Docker Compose
- PostgreSQL
- Redis

### Backend Setup
```bash
# Install Go dependencies
cd backend
go mod tidy

# Run services
make run-services

# Or run individually
go run cmd/user-service/main.go
go run cmd/product-service/main.go
go run cmd/cart-service/main.go
go run cmd/order-service/main.go
go run cmd/payment-service/main.go
go run cmd/notification-service/main.go
go run cmd/api-gateway/main.go
```

### Frontend Setup
```bash
# Install dependencies
cd frontend
npm install

# Start development server
npm run dev

# Build for production
npm run build
```

### Docker Setup
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

## 📁 Project Structure

```
e-commerce/
├── backend/                    # Go backend services
│   ├── cmd/                   # Service entry points
│   ├── internal/              # Private application code
│   ├── pkg/                   # Public packages
│   ├── api/                   # API definitions
│   ├── configs/               # Configuration files
│   ├── scripts/               # Database scripts
│   └── go.mod                 # Go module file
├── frontend/                  # React frontend
│   ├── src/                   # Source code
│   ├── public/                # Static assets
│   ├── components/            # React components
│   ├── pages/                 # Page components
│   ├── store/                 # Redux store
│   ├── services/              # API services
│   └── package.json           # Node dependencies
├── infrastructure/             # Infrastructure configs
│   ├── docker/                # Docker configurations
│   ├── monitoring/            # Monitoring setup
│   └── database/              # Database schemas
├── docker-compose.yml         # Service orchestration
└── Makefile                   # Development commands
```

## 🔧 Configuration

### Environment Variables
Copy `.env.example` to `.env` and configure:
- Database connections
- JWT secrets
- Payment gateway keys
- Email/SMS credentials

### Service Configuration
Each service has its own config file in `backend/configs/`

## 📊 Features

### Backend Features
- **RESTful APIs** - Clean, documented endpoints
- **gRPC** - High-performance inter-service communication
- **JWT Authentication** - Secure token-based auth
- **Database Migrations** - Automated schema management
- **Caching** - Redis-based caching layer
- **Message Queues** - RabbitMQ for async processing
- **Monitoring** - Prometheus metrics and health checks
- **Logging** - Structured logging with correlation IDs

### Frontend Features
- **Responsive Design** - Mobile-first approach
- **Dark/Light Theme** - User preference support
- **Real-time Updates** - Live cart and order updates
- **Search & Filters** - Advanced product discovery
- **User Dashboard** - Order history and profile management
- **Admin Panel** - Product and user management
- **Payment Integration** - Stripe and PayPal support

## 🧪 Testing

### Backend Testing
```bash
# Run all tests
make test

# Run specific service tests
go test ./internal/user-service/...

# Run with coverage
make test-coverage

# Run integration tests
make test-integration
```

### Frontend Testing
```bash
# Run unit tests
npm test

# Run with coverage
npm run test:coverage

# Run E2E tests
npm run test:e2e
```

## 🚀 Deployment

### Production
- **Kubernetes** - Container orchestration
- **Terraform** - Infrastructure as code
- **CI/CD** - GitHub Actions automation
- **Monitoring** - Grafana dashboards
- **Logging** - ELK stack integration

### Development
- **Hot Reload** - Backend and frontend
- **Docker Compose** - Local development
- **Database Seeding** - Sample data
- **API Documentation** - Swagger/OpenAPI

## 📈 Performance

- **Horizontal Scaling** - Service replication
- **Load Balancing** - Nginx/Traefik
- **Caching Strategy** - Multi-layer caching
- **Database Optimization** - Connection pooling, indexing
- **CDN Integration** - Static asset delivery

## 🔒 Security

- **JWT Tokens** - Secure authentication
- **Rate Limiting** - API abuse prevention
- **Input Validation** - Request sanitization
- **HTTPS Enforcement** - Secure communication
- **CORS Configuration** - Cross-origin protection
- **SQL Injection Prevention** - Parameterized queries

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

MIT License - see LICENSE file for details

## 🆘 Support

For issues and questions:
- Create an issue in the repository
- Check the documentation
- Review the troubleshooting guide
