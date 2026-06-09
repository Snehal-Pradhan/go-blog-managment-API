<div>
  <img alt="Project Status" src="https://img.shields.io/badge/Project%20Status-Completed%20/%20Stable-success">
</div>
<br>
<div align="center">
  <img src="public/logo.png" alt="go-gin-example" width="25%">
</div>


<h3 align="center">
  go-gin-example
  <br/>
  RESTful Blog Management API
</h3>

<p align="center">
    <a href="#features"> Features </a>·
    <a href="#architecture"> Architecture </a>·
    <a href="#api-endpoints"> API Endpoints </a>·
    <a href="#project-structure"> Project Structure </a>·
    <a href="#quick-start"> Quick Start </a>·
    <a href="#deployment"> Deployment </a>
</p>

A RESTful blog management API built with Go and the Gin web framework. Feature-rich with JWT authentication, MySQL persistence, Redis caching, image upload, QR code generation, Excel import/export, and interactive Swagger documentation.

## Features

| Core API | Data Layer | Advanced |
|----------|-----------|----------|
| Gin routing & route groups | GORM models & auto-migrate | JWT authentication middleware |
| Unified JSON responses (code/msg/data) | MySQL connection & config | Redis caching (cache-aside) |
| Form binding & validation (beego) | Auto timestamps (CreatedOn/ModifiedOn) | Image upload & validation |
| Pagination helper | Soft delete (DeletedOn) | QR code generation |
| Layered architecture (Handler → Service → Model) | Table prefix & singular naming | Excel export/import |
| Request logging & panic recovery | Belongs-to relations & preloading | Poster image generation |
| Swagger API docs | GORM callbacks | Static file serving |

## Architecture

The project follows a **3-layer architecture**:

```
┌─────────────────────────────────────────────────────────────┐
│                    Router / Handler                          │
│  (routers/router.go, routers/api/)                          │
│  Parse request, bind form, call service, return response    │
├─────────────────────────────────────────────────────────────┤
│                    Service Layer                             │
│  (service/auth_service/, service/tag_service/, etc.)        │
│  Business logic, caching decisions, orchestration           │
├─────────────────────────────────────────────────────────────┤
│                    Model / Data Layer                        │
│  (models/tag.go, models/article.go, models/auth.go)         │
│  GORM queries, DB interactions                              │
└─────────────────────────────────────────────────────────────┘
```

Cross-cutting concerns (config, logging, Redis, utility) live in `pkg/`.

## API Endpoints

### Public

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth` | Authenticate, returns JWT token |
| GET | `/swagger/*any` | Swagger API docs UI |
| POST | `/upload` | Upload an image file |
| POST | `/tags/export` | Export tags to Excel |
| POST | `/tags/import` | Import tags from Excel |

### Protected (JWT token required as query parameter `?token=...`)

#### Tags

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/tags` | List tags (paginated, filterable) |
| POST | `/api/v1/tags` | Create a tag |
| PUT | `/api/v1/tags/:id` | Update a tag |
| DELETE | `/api/v1/tags/:id` | Delete a tag (soft delete) |

#### Articles

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/articles` | List articles (paginated, filterable) |
| GET | `/api/v1/articles/:id` | Get a single article |
| POST | `/api/v1/articles` | Create an article |
| PUT | `/api/v1/articles/:id` | Update an article |
| DELETE | `/api/v1/articles/:id` | Delete an article (soft delete) |
| POST | `/api/v1/articles/poster/generate` | Generate article poster with QR code |

## Project Structure

```
├── main.go                      # Entry point
├── conf/
│   └── app.ini                  # Application configuration
├── middleware/
│   └── jwt/
│       └── jwt.go               # JWT authentication middleware
├── models/
│   ├── models.go                # GORM setup, callbacks, Model base struct
│   ├── tag.go                   # Tag model and CRUD operations
│   ├── article.go               # Article model and CRUD operations
│   └── auth.go                  # Auth model (username/password verification)
├── routers/
│   ├── router.go                # Route registration
│   └── api/
│       ├── auth.go              # Authentication handler
│       ├── upload.go            # Image upload handler
│       └── v1/
│           ├── tag.go           # Tag CRUD + export/import handlers
│           └── article.go       # Article CRUD + poster generation handler
├── service/
│   ├── auth_service/            # Authentication business logic
│   ├── tag_service/             # Tag CRUD + Excel export/import
│   ├── article_service/         # Article CRUD + poster generation
│   └── cache_service/           # Redis cache key generation
├── pkg/
│   ├── setting/                 # INI configuration loading
│   ├── app/                     # Form binding, unified response helpers
│   ├── e/                       # Error codes and message mapping
│   ├── logging/                 # File-based leveled logger
│   ├── file/                    # File system utilities
│   ├── gredis/                  # Redis connection pool and operations
│   ├── util/                    # JWT, MD5, pagination helpers
│   ├── upload/                  # Image validation and path helpers
│   ├── export/                  # Excel path helpers
│   └── qrcode/                  # QR code generation
├── docs/                        # Swagger documentation
└── runtime/                     # Runtime files (logs, uploads, qrcodes, exports)
```

## Quick Start

### Prerequisites

- Go 1.13+
- MySQL 5.7+ (or 8.0 for Apple Silicon)
- Redis

### 1. Start Dependencies

```bash
# MySQL
docker run --name gin-mysql \
  -e MYSQL_ROOT_PASSWORD=rootroot \
  -e MYSQL_DATABASE=blog \
  -p 3306:3306 \
  -d mysql:8.0

# Redis
docker run --name gin-redis \
  -p 6379:6379 \
  -d redis
```

### 2. Initialize Database

```bash
docker exec gin-mysql mysql -uroot -prootroot blog -e "
CREATE TABLE IF NOT EXISTS blog_tag (
    id int(10) unsigned NOT NULL AUTO_INCREMENT,
    name varchar(100) DEFAULT '',
    created_by varchar(100) DEFAULT '',
    modified_by varchar(100) DEFAULT '',
    state tinyint(3) unsigned DEFAULT '1',
    created_on int(10) unsigned DEFAULT '0',
    modified_on int(10) unsigned DEFAULT '0',
    deleted_on int(10) unsigned DEFAULT '0',
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS blog_article (
    id int(10) unsigned NOT NULL AUTO_INCREMENT,
    tag_id int(10) unsigned DEFAULT '0',
    title varchar(100) DEFAULT '',
    \`desc\` varchar(255) DEFAULT '',
    content text,
    cover_image_url varchar(255) DEFAULT '',
    created_by varchar(100) DEFAULT '',
    modified_by varchar(100) DEFAULT '',
    state tinyint(3) unsigned DEFAULT '1',
    created_on int(10) unsigned DEFAULT '0',
    modified_on int(10) unsigned DEFAULT '0',
    deleted_on int(10) unsigned DEFAULT '0',
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

CREATE TABLE IF NOT EXISTS blog_auth (
    id int(10) unsigned NOT NULL AUTO_INCREMENT,
    username varchar(50) DEFAULT '',
    password varchar(50) DEFAULT '',
    PRIMARY KEY (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8;

INSERT IGNORE INTO blog_auth (id, username, password) VALUES (1, 'admin', '123456');
"
```

### 3. Build and Run

```bash
go build -o go-gin-example .
./go-gin-example
```

### 4. Test

```bash
# Authenticate and get a JWT token
TOKEN=$(curl -s -X POST http://localhost:8000/auth \
  -d 'username=admin&password=123456' | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['token'])")

# Create a tag
curl -s -X POST "http://localhost:8000/api/v1/tags?token=$TOKEN" \
  -d 'name=Go&created_by=admin&state=1'

# List tags
curl -s "http://localhost:8000/api/v1/tags?token=$TOKEN"

# Create an article
curl -s -X POST "http://localhost:8000/api/v1/articles?token=$TOKEN" \
  -d 'tag_id=1&title=Hello&desc=world&content=My content&created_by=admin&state=1'

# Upload an image
curl -s -X POST http://localhost:8000/upload \
  -F "image=@/path/to/image.jpg"
```

## Deployment

```bash
# Build binary
go build -o go-gin-example .

# Docker
docker build -t go-gin-example .
docker run -p 8000:8000 go-gin-example
```

## License

[MIT](LICENSE)
