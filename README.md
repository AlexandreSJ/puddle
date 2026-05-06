
<div align="center">
<h1>Puddle</h1>
  <p>
    A lightweight REST API built with Go and the Gin framework, featuring automatic OpenAPI 3.1 documentation and a clean layered architecture. 
  </p>
  <a href="https://go.dev/">
    <img src="https://img.shields.io/badge/Go-1.26.2-00ADD8?style=flat-square&logo=go" alt="Go Version" />
  </a>
  <a href="https://github.com/gin-gonic/gin">
    <img src="https://img.shields.io/badge/Gin-Framework-00ADD8?style=flat-square&logo=go" alt="Framework" />
  </a>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/License-MIT-yellow?style=flat-square" alt="License: MIT" />
  </a>
  <a href="https://swagger.io/specification/">
    <img src="https://img.shields.io/badge/API-OpenAPI%203.1-green?style=flat-square" alt="API Docs" />
  </a>
  <a href="https://github.com/AlexandreSJ">
    <img src="https://img.shields.io/badge/GitHub-AlexandreSJ-red?style=flat-square" alt="AlexandreSJ Github" />
  </a>
</div>

<div align="center">
  <a href="https://git.io/typing-svg"><img src="https://readme-typing-svg.herokuapp.com?font=Zain&size=22&duration=2000&pause=6000&color=FFFFFF&center=true&vCenter=true&width=435&lines=this+is+a+portfolio+rest+api+o%2F;it's+a+puddle%2C+not+a+poodle;don't+cry+over+the+spilled+poodles;can+you+see+the+reflection%3F;splat%2C+splat%2C+splat!;oh%2C+my+sock+got+wet;well%2C+it's+not+a+well...;can't+create+a+storm+on+it;can't+even+create+a+drizzle;you+sure+like+to+read%2C+good+for+you!;i+appreciate+you+being+here;where+are+my+ducks+now...;what+is+the+biggest+puddle%3F+;what+is+the+smallest+lake%3F;it+is+all+puddle;always+has+been" alt="Typing SVG" /></a>
</div>

## Features

I followed <a href="https://go.dev/doc/tutorial/web-service-gin">this</a> example, and went freestyle on some cool stuff i was learning. Feel free to check it out!

- **Gin Framework** - Fast HTTP web framework with middleware support
- **Zero-annotation API Documentation** - Automatic OpenAPI 3.1 spec generation with [gin-docs](https://github.com/MUKE-coder/gin-docs)
- **Layered Architecture** - Clean separation of concerns (handlers → store → data)
- **Dependency Injection** - Handler dependencies injected at startup
- **Interactive API Docs** - Swagger UI and Scalar UI out of the box
- **Hot Reload** - Development with [Air](https://github.com/cosmtrek/air) for rapid iteration
- **TUI Components** - Terminal User Interface using the Charm ecosystem (planned)

## Project Structure

```
puddle/
├── cmd/
│   └── puddle/
│       └── main.go              # Application entry point
├── internal/
│   ├── model/                   # Data structures (structs, DTOs)
│   │   └── album.go
│   ├── store/                   # Data access layer (in-memory / DB)
│   │   └── album.go
│   ├── handler/                 # HTTP handlers (presentation layer)
│   │   ├── ping.go
│   │   └── album.go
│   ├── router/                  # Route registration and gin.Engine setup
│   │   └── router.go
│   └── config/                  # Configuration parsing and management
├── build/                       # Compiled binary (git-ignored)
├── docs/                        # Documentation
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
└── Makefile                     # Build automation
```

## Architecture

Puddle follows a **layered architecture pattern**:

```
HTTP Request → handler → store → Data
                 ↓
           JSON Response
```

- **Handlers** - Parse requests, delegate to store, format responses (no business logic)
- **Store** - Data access layer handling CRUD operations (currently in-memory, swappable)
- **Models** - Data structures shared across layers

Dependency injection is used to wire components in `main.go`:

```go
albumStore := store.NewAlbumStore()
albumHandler := handler.NewAlbumHandler(albumStore)
r := router.SetupRouter(albumHandler)
```

## Getting Started

If you want to install this project and try for yourself, jsut keep reading this section.

### Prerequisites

- Go 1.26.2 or later
- (Optional) [Air](https://github.com/cosmtrek/air) for hot reload

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/puddle.git
cd puddle

# Build the project
make build
```

### Run

```bash
# Run the server
./build/puddle

# Or with hot reload during development
make run
```

The server starts on `http://localhost:8081`.

### API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/ping` | Health check |
| GET | `/api/v1/albums` | List all albums |
| GET | `/api/v1/albums/:id` | Get album by ID |
| POST | `/api/v1/albums` | Create a new album |
| DELETE | `/api/v1/albums/:id` | Delete an album |

## API Documentation

Interactive API documentation is available at:

- **Swagger UI**: [http://localhost:8081/docs](http://localhost:8081/docs)
- **Scalar UI**: [http://localhost:8081/docs?ui=scalar](http://localhost:8081/docs?ui=scalar)
- **OpenAPI Spec**: [http://localhost:8081/docs/openapi.json](http://localhost:8081/docs/openapi.json)

## Development

### Running with hot reload

```bash
make run
```

This uses [Air](https://github.com/cosmtrek/air) to automatically rebuild on file changes.

### Clean build artifacts

```bash
make clean
```

### Tidy dependencies

```bash
make tidy
```

## Example

Create a new album:

```bash
curl -X POST http://localhost:8081/api/v1/albums \
  -H "Content-Type: application/json" \
  -d '{"id": "1", "title": "Blue Train", "artist": "John Coltrane", "price": 56.99}'
```

List all albums:

```bash
curl http://localhost:8081/api/v1/albums
```

## Documentation

What i think is pretty cool is that you can easily open OpenAPI Swagger, which is usually automatically created, and then switch with ScalarUI.

Just call `/docs` and change the view by clicking on the top-right button, or open:

```bash
http://localhost:8081/docs?ui=swagger

#or

http://localhost:8081/docs?ui=scalar

``` 

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<img src="https://capsule-render.vercel.app/api?type=waving&height=100&color=0:aabbff,50:aabbee,100:cceeff&text=🦆&section=footer&reversal=true&fontSize=22&fontAlign=50&fontColor=555555&textBg=false&fontAlignY=60">