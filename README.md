# 🚀 Go Log Stream

A high-performance, real-time log streaming service built with Go. Stream log files over HTTP using Server-Sent Events (SSE) with support for filtering, multiple concurrent clients, and graceful shutdown.

![Dashboard Preview](./assets/stream.png)

## ✨ Features

- **Real-time Streaming**: Continuous log streaming using Server-Sent Events (SSE)
- **Smart Filtering**: Filter logs by level (ERROR, WARN, INFO)
- **Multi-client Support**: Handle multiple concurrent client connections efficiently
- **Graceful Shutdown**: Proper cleanup and connection handling
- **Zero Dependencies**: Pure Go standard library implementation

## 🏗️ Architecture

```
┌─────────────┐
│  Log File   │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│  Log Reader     │
│  + Filtering    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  Broadcasting   │
│   to Clients    │
└────────┬────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌────────┐ ┌────────┐
│Client 1│ │Client N│
└────────┘ └────────┘
```

## 🚀 Quick Start

### Prerequisites

- Go 1.25 or higher

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/go-stream.git
cd go-stream

# Run the application
go run main.go
```

### Basic Usage

```bash
# Start with default settings
go run main.go

# Specify custom log file and port
go run main.go -log=/path/to/your.log -port=8080

# Filter only errors
go run main.go -filter=ERROR

# Filter errors and warnings
go run main.go -filter=WARN
```

### Command Line Options

| Flag | Default | Description |
|------|---------|-------------|
| `-log` | `application.log` | Path to the log file to stream |
| `-port` | `8080` | HTTP server port |
| `-filter` | `INFO` | Log level filter (ERROR, WARN, INFO) |

## 🎯 Usage Examples

### Access the Web Interface

Open your browser and navigate to:
```
http://localhost:8080
```

### Stream Logs via HTTP Client

```bash
# Using curl
curl http://localhost:8080/stream

# Using httpie
http --stream http://localhost:8080/stream
```

### Check Server Statistics

```bash
curl http://localhost:8080/stats
```

Response:
```json
{
  "connected_clients": 3,
  "filter_level": "ERROR",
  "log_file": "application.log"
}
```

### Generate Test Logs

```bash
# Generate continuous random logs
./generate-logs.sh
```

## 🔧 Development

### Project Structure

```
go-stream/
├── main.go              # Main application
├── application.log      # Sample log file
├── generate-logs.sh     # Log generation script
├── README.md
├── Dockerfile
└── go.mod
```

### Key Components

#### LogStreamer
Main struct that handles:
- Client connection management
- Log filtering based on level
- Broadcasting messages to all connected clients

#### Stream Handler
HTTP handler that:
- Establishes SSE connection
- Sends real-time log updates
- Handles client disconnection

### Building

```bash
# Build binary
go build -o log-streamer main.go

# Run binary
./log-streamer -log=application.log -port=8080
```

## 🐳 Docker Support

```bash
# Build image
docker build -t go-log-stream .

# Run container
docker run -p 8080:8080 -v $(pwd)/application.log:/app/application.log go-log-stream

# With custom filter
docker run -p 8080:8080 -v $(pwd)/logs:/logs go-log-stream -log=/logs/app.log -filter=ERROR
```

## 📧 Contact


Project Link: [https://github.com/mstfsu/go-log-stream](https://github.com/mstfsu/go-log-stream)

---

⭐ If you find this project useful, please consider giving it a star!

**Made with ❤️ and Go**
