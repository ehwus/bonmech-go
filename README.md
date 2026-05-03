# BonMech - Go Server Migration

This repository contains the migrated BonMech website with a Go backend server handling form submissions via SMTP2GO.

## Architecture

- **Frontend**: React + TypeScript + Vite (unchanged from original)
- **Backend**: Go 1.23 HTTP server with embedded static files
- **Email**: SMTP2GO integration for form submissions
- **Deployment**: Docker multi-stage build for Coolify

## Prerequisites

- [Mise](https://mise.jdx.dev/) for Go version management
- [Bun](https://bun.sh/) for frontend development
- SMTP2GO account with verified sending domain

## Quick Start

### 1. Environment Setup

```bash
# Install Go via Mise
mise install

# Copy environment template
cp .env.example .env

# Edit .env with your SMTP2GO credentials
# SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM, SMTP_TO
```

### 2. Local Development

```bash
# Make scripts executable
chmod +x scripts/*.sh

# Run development environment
# This starts both Go backend (port 8080) and Vite dev server (port 5173)
./scripts/dev.sh
```

The frontend dev server will proxy API requests to the Go backend automatically.

### 3. Local Production Build

```bash
# Build both frontend and Go binary
./scripts/build.sh

# Run the server
./bonmech-server
```

## Project Structure

```
bonmech/
├── .mise.toml              # Go 1.23 version config
├── go.mod                  # Go dependencies
├── main.go                 # Main HTTP server
├── server/
│   ├── handlers.go         # API and static file handlers
│   ├── email.go            # SMTP2GO integration
│   └── middleware.go       # Logging & security headers
├── frontend/               # React application
│   ├── src/
│   ├── public/
│   └── vite.config.ts      # Dev proxy config
├── dist/                   # Built frontend (embedded in binary)
├── Dockerfile              # Multi-stage build
├── .env.example            # Environment template
├── scripts/
│   ├── dev.sh              # Local development
│   └── build.sh            # Production build
└── README.md
```

## Environment Variables

| Variable        | Description                  | Example                  |
|-----------------|------------------------------|--------------------------|
| `SMTP_HOST`     | SMTP2GO server               | `mail.smtp2go.com`       |
| `SMTP_PORT`     | SMTP port (TLS)              | `587`                    |
| `SMTP_USERNAME` | SMTP2GO username/API key     | `your-username`          |
| `SMTP_PASSWORD` | SMTP2GO password             | `your-api-key`           |
| `SMTP_FROM`     | Verified sender address      | `noreply@bonmech.ca`     |
| `SMTP_TO`       | Recipient email              | `info@bonmech.ca`        |
| `PORT`          | Server port                  | `8080`                   |
| `RATE_LIMIT`    | Max submissions/hour/IP      | `10`                     |

## Deployment (Coolify)

### Dockerfile Build

Coolify will automatically use the multi-stage Dockerfile:

1. **Stage 1**: Build frontend with Bun
2. **Stage 2**: Build Go binary with embedded static files
3. **Stage 3**: Minimal Alpine runtime (~15-20MB)

### Coolify Configuration

- **Repository**: `https://github.com/ehwus/bonmech`
- **Build Method**: Dockerfile
- **Port**: 8080
- **Environment Variables**: Set via Coolify UI (see table above)
- **Health Check**: `GET /health`

## API Endpoints

### `POST /api/submit-form`

Submit appointment form.

**Request:**
```json
{
  "name": "John Doe",
  "service": "Leak Detection and Repair",
  "email": "john@example.com",
  "phone": "555-0100",
  "location": "123 Main St",
  "message": "Need urgent repair"
}
```

**Response (Success):**
```json
{
  "success": true,
  "message": "Form submitted successfully. We'll contact you soon!"
}
```

**Response (Error):**
```json
{
  "success": false,
  "message": "Invalid email format"
}
```

### `GET /health`

Health check endpoint.

**Response:**
```json
{
  "status": "ok"
}
```

## Security Features

- **Rate Limiting**: 10 submissions per IP per hour
- **Input Validation**: Email format, required fields
- **Sanitization**: All form inputs cleaned
- **CORS**: Same-origin only
- **HTTPS**: Handled by Coolify TLS termination
- **No Credential Logging**: SMTP auth redacted from logs

## Testing

### Local Testing

1. Start dev environment: `./scripts/dev.sh`
2. Visit: http://localhost:5173
3. Submit test form
4. Check email at `info@bonmech.ca`

### Staging (Coolify)

1. Deploy to staging environment
2. Test form submission end-to-end
3. Verify email delivery
4. Monitor logs for errors

## Migration Checklist

- [x] Go server implementation
- [x] SMTP2GO integration
- [x] Frontend updated to use `/api/submit-form`
- [x] Vite proxy configured for development
- [x] Dockerfile created
- [x] Development scripts added
- [ ] SMTP2GO account setup and domain verified
- [ ] Coolify staging deployment
- [ ] End-to-end testing
- [ ] Production deployment

## Rollback Plan

If issues arise:

1. Revert Coolify deployment to previous version
2. Temporarily restore Formspree endpoint in `Form.tsx`
3. Keep Formspree account active for 14 days post-migration

## Support

For issues or questions about this migration, refer to the original migration plan: `MIGRATION_PLAN.html`
