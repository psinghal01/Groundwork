# Groundwork

A production-ready monorepo template for building scalable web applications with Go backend and TypeScript frontend. Built with modern best practices, clean architecture, and comprehensive tooling.

## Features

- **Monorepo Structure**: Organized with Turborepo for efficient builds and development
- **Go Backend**: High-performance REST API with Echo framework
- **Authentication**: Integrated Clerk SDK for secure user management
- **Database**: PostgreSQL with migrations and connection pooling
- **Background Jobs**: Redis-based async job processing with Asynq
- **Observability**: New Relic APM integration and structured logging
- **Email Service**: Transactional emails with Resend and HTML templates
- **Testing**: Comprehensive test infrastructure with Testcontainers
- **API Documentation**: OpenAPI/Swagger specification
- **Security**: Rate limiting, CORS, secure headers, and JWT validation

## Project Structure

```
Groundwork/
├── apps/backend/          # Go backend application (+ Dockerfile)
├── apps/frontend/         # React frontend application (+ Dockerfile, nginx.conf)
├── packages/              # Shared packages (zod, openapi, emails)
├── docker-compose.yml     # Full-stack Docker Compose setup
├── package.json           # Monorepo configuration
├── turbo.json             # Turborepo configuration
└── README.md              # This file
```

## Quick Start

### Run with Docker Compose (Recommended)

Prerequisites: Docker Desktop / Docker Engine with Compose v2.24+.

1. Clone the repository and copy the backend environment template:
```bash
git clone https://github.com/psinghal01/Groundwork.git
cd Groundwork
cp apps/backend/.env.sample apps/backend/.env
```
Fill in the required `BOILERPLATE_*` values in `apps/backend/.env` (make sure `BOILERPLATE_SERVER_CORS_ALLOWED_ORIGINS` includes `http://localhost:3000`).  
`docker-compose.yml` automatically overrides `BOILERPLATE_DATABASE_HOST`, `BOILERPLATE_DATABASE_PORT`, and `BOILERPLATE_REDIS_ADDRESS` to use the container network.

2. Start the entire stack (PostgreSQL 16, Redis 8, Go backend, React frontend):
```bash
docker compose up --build
```
*(Or run detached with `docker compose up --build -d`.)*

3. Open the services:
- **Frontend**: `http://localhost:3000`
- **Backend API**: `http://localhost:8080`
- **Health Check**: `http://localhost:8080/status`
- **OpenAPI Docs**: `http://localhost:8080/docs`

4. Stop services:
```bash
docker compose down      # Stop containers, keep DB/Redis data
docker compose down -v   # Stop containers and wipe DB/Redis volumes
```

> **Note:** Migrations run automatically on backend startup when `BOILERPLATE_PRIMARY_ENV` is not `local`. If you change `VITE_*` variables for the frontend (e.g. `VITE_CLERK_PUBLISHABLE_KEY`), rebuild with `docker compose up --build frontend` since Vite bakes them at build time.

---

### Local Development (Without Docker)

#### Prerequisites

- Go 1.24 or higher
- Node.js 22+ and Bun
- PostgreSQL 16+
- Redis 8+

### Installation

1. Clone the repository:
```bash
git clone https://github.com/psinghal01/Groundwork.git
cd Groundwork
```

2. Install dependencies:
```bash
# Install frontend dependencies
bun install

# Install backend dependencies
cd apps/backend
go mod download
```

3. Set up environment variables:
```bash
cp apps/backend/.env.sample apps/backend/.env
# Edit apps/backend/.env with your configuration
```

4. Start the database and Redis.

5. Run database migrations:
```bash
cd apps/backend
task migrations:up
```

6. Start the development server:
```bash
# From root directory
bun dev

# Or just the backend
cd apps/backend
task run
```

The API will be available at `http://localhost:8080`

## Development

### Available Commands

```bash
# Backend commands (from backend/ directory)
task help              # Show all available tasks
task run               # Run the application
task migrations:new    # Create a new migration
task migrations:up     # Apply migrations
task test              # Run tests
task tidy              # Format code and manage dependencies

# Frontend commands (from root directory)
bun dev                # Start development servers
bun build              # Build all packages
bun lint               # Lint all packages
```

### Environment Variables

The backend uses environment variables prefixed with `BOILERPLATE_`. Key variables include:

- `BOILERPLATE_DATABASE_*` - PostgreSQL connection settings
- `BOILERPLATE_SERVER_*` - Server configuration
- `BOILERPLATE_AUTH_*` - Authentication settings
- `BOILERPLATE_REDIS_*` - Redis connection
- `BOILERPLATE_EMAIL_*` - Email service configuration
- `BOILERPLATE_OBSERVABILITY_*` - Monitoring settings

See `apps/backend/.env.sample` for a complete list.

## Architecture

This boilerplate follows clean architecture principles:

- **Handlers**: HTTP request/response handling
- **Services**: Business logic implementation
- **Repositories**: Data access layer
- **Models**: Domain entities
- **Infrastructure**: External services (database, cache, email)

## Testing

```bash
# Run backend tests
cd apps/backend
go test ./...

# Run with coverage
go test -cover ./...

# Run integration tests (requires Docker)
go test -tags=integration ./...
```

### Production Considerations

1. Use environment-specific configuration
2. Enable production logging levels
3. Configure proper database connection pooling
4. Set up monitoring and alerting
5. Use a reverse proxy (nginx, Caddy)
6. Enable rate limiting and security headers
7. Configure CORS for your domains

## License

This project is licensed under the MIT License - see the LICENSE file for details.
