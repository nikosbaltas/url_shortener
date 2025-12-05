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
- **Custom Short Codes** - Allow users to specify their own aliases
- **Authentication** - User accounts and private URL management
