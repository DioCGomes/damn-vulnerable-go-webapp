# DVGA - Damn Vulnerable Go Application

```text
+-----------------------------------------------------------------------------------+
|                                                                                   |
|   WARNING: INTENTIONALLY VULNERABLE APPLICATION                                   |
|                                                                                   |
|   DO NOT deploy to production or expose to the internet.                          |
|   Use only for educational purposes in isolated environments.                     |
|                                                                                   |
+-----------------------------------------------------------------------------------+
```

A deliberately vulnerable web application written in GoLang designed for learning/testing security vulnerabilities in a safe, controlled environment.

**Disclaimer:** Vibecode involved

## Quick Start

### Option 1: Docker / nerdctl (Recommended)

```bash
# Using nerdctl (Rancher Desktop)
nerdctl compose up -d --build

# Or using docker
docker compose up -d --build

# Or using make (auto-detects nerdctl/docker)
make compose-up
```

The application will be available at `http://localhost:8080`

### Option 2: Local Build

Prerequisites:

- Go 1.21 or later
- GCC (for SQLite compilation)

```bash
# Clone the repository
git clone https://github.com/DioCGomes/damn-vulnerable-go-webapp.git
cd damn-vulnerable-go-webapp

# Using Make
make deps
make run

# Or run directly
go mod download
go run main.go
```

## Docker Deployment

### Build and Run with nerdctl/docker

```bash
# Build the image
nerdctl build -t dvga-gophermart .

# Run the container
nerdctl run -d --name dvga-gophermart -p 8080:8080 dvga-gophermart

# View logs
nerdctl logs -f dvga-gophermart

# Stop and remove
nerdctl stop dvga-gophermart
nerdctl rm dvga-gophermart
```

### Using Compose

```bash
# Start (builds if needed)
nerdctl compose up -d --build

# View logs
nerdctl compose logs -f

# Stop
nerdctl compose down

# Stop and remove volumes
nerdctl compose down -v
```

### Make Targets for Docker

| Target        | Description                           |
|---------------|---------------------------------------|
| docker-build  | Build the Docker image                |
| docker-run    | Run the container                     |
| docker-stop   | Stop and remove the container         |
| docker-logs   | View container logs                   |
| docker-shell  | Open a shell in the container         |
| docker-clean  | Remove image and containers           |
| compose-up    | Start with compose                    |
| compose-down  | Stop compose                          |
| compose-logs  | View compose logs                     |

## Demo Accounts

| Username    | Password      | Role  |
|-------------|---------------|-------|
| john_doe    | password123   | User  |
| jane_smith  | jane2024      | User  |
| bob_wilson  | bobsecure     | User  |

## Make Targets (Local Development)

| Target     | Description                             |
|------------|-----------------------------------------|
| deps       | Download and tidy Go dependencies       |
| build      | Build the application binary            |
| run        | Run the application                     |
| clean      | Remove build artifacts and database     |
| reset-db   | Delete the database                     |
| help       | Show all available targets              |

### Vulnerability Categories to Explore

- Authentication and session management
- Injection flaws (SQL, Command)
- Cross-Site Scripting (XSS)
- Broken Access Control
- Insecure Direct Object References (IDOR)
- Cross-Site Request Forgery (CSRF)
- Server-Side Request Forgery (SSRF)
- Insecure file upload
- Sensitive data exposure
- Security misconfiguration

## Project Structure

```text
damn-vulnerable-go-webapp/
├── main.go              # Main application with all handlers
├── go.mod               # Go module file
├── Makefile             # Build automation
├── Dockerfile           # Container image definition
├── docker-compose.yml   # Compose configuration
├── .dockerignore        # Docker build exclusions
├── gophermart.db        # SQLite database (created on first run)
├── templates/           # HTML templates
│   ├── home.html
│   ├── login.html
│   ├── register.html
│   ├── dashboard.html
│   ├── products.html
│   ├── product_detail.html
│   ├── search.html
│   ├── profile.html
│   ├── profile_edit.html
│   ├── messages.html
│   ├── orders.html
│   ├── settings.html
│   ├── transfer.html
│   ├── admin.html
│   ├── admin_users.html
│   ├── admin_backup.html
│   ├── admin_ping.html
│   └── admin_fetch.html
├── static/              # Static assets
├── uploads/             # User uploaded files
└── backups/             # Database backups
```
