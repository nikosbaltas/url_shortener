# URL Shortener

A simple, high-performance URL shortener built with Go, PostgreSQL, and Redis.

## Features

- Shorten long URLs to compact codes
- Fast redirects with Redis caching
- Click tracking
- URL expiration support
- RESTful API

## How It Works

- **Snowflake IDs** - Generates distributed, collision-free unique IDs without database coordination
- **BASE62 Encoding** - Converts IDs to short, URL-safe codes (e.g., `aB3xK9`)
- **Cache-Aside Pattern** - Redis caching with lazy loading for fast redirects and graceful degradation
- **Asynchronous Analytics** - Tracks clicks without blocking redirect responses

## Quick Start

### Using Docker Compose

```bash
# Start all services
docker-compose up -d

# The API will be available at http://localhost:8000
```

### Local Development

```bash
# Copy environment file
cp .env.example .env

# Start dependencies
docker-compose -f docker-compose.dev.yml up -d

# Run the application
make run
```

## API Endpoints

### Create Short URL

```bash
POST /urls
Content-Type: application/json

{
  "long_url": "https://example.com/very/long/url"
}
```

### Redirect to Long URL

```bash
GET /:code
```

### Get URL Info

```bash
GET /urls/:code
```

### List All URLs

```bash
GET /urls
```

### Delete URL

```bash
DELETE /urls/:code
```

### Update URL

Update one or more fields of an existing URL by ID. All fields are optional - only provide the fields you want to update.

```bash
PUT /urls/:id
Content-Type: application/json

{
  "short_code": "custom123",      // Optional: Update the short code
  "long_url": "https://...",      // Optional: Update the destination URL
  "expires_at": "2025-12-20T..."  // Optional: Update expiration time
}
```

**Validation Rules for `short_code`:**
- Must be 1-10 characters
- Alphanumeric only (0-9, a-z, A-Z)
- Cannot use reserved words: `urls`, `health`, `api`, `admin`
- Must be unique (returns 409 Conflict if duplicate)

**Example:**

```bash
# Update only the long URL
curl -X PUT http://localhost:8000/urls/161224 \
  -H "Content-Type: application/json" \
  -d '{"long_url": "https://example.com/updated"}'

# Update the short code
curl -X PUT http://localhost:8000/urls/161224 \
  -H "Content-Type: application/json" \
  -d '{"short_code": "mycode123"}'

# Update multiple fields
curl -X PUT http://localhost:8000/urls/161224 \
  -H "Content-Type: application/json" \
  -d '{
    "short_code": "new123",
    "long_url": "https://example.com/new",
    "expires_at": "2025-12-20T10:00:00Z"
  }'
```

### Get URL Info by ID

```bash
GET /urls/:id
```

### Health Check

```bash
GET /health
```

## Configuration

Set these environment variables in `.env`:

- `DB_SOURCE` - PostgreSQL connection string
- `SERVER_PORT` - Server port (default: :8000)
- `BASE_URL` - Base URL for shortened links
- `REDIS_ADDR` - Redis address (default: localhost:6379)
- `NODE_ID` - Snowflake node ID (0-1024)

## Tech Stack

- **Go** - Backend language
- **Gin** - HTTP framework
- **PostgreSQL** - Primary database
- **Redis** - Caching layer
- **Docker** - Containerization

## Future Enhancements

- **Rate Limiting** - Prevent abuse with per-IP request throttling
- **Authentication** - User accounts and private URL management
- **Analytics Dashboard** - Detailed click analytics and statistics
