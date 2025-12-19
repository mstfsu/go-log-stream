package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

type LogLevel string

const (
	ERROR LogLevel = "ERROR"
	WARN  LogLevel = "WARN"
	INFO  LogLevel = "INFO"
)

type LogStreamer struct {
	logFile     string
	filterLevel LogLevel
	clients     map[chan string]bool
	mu          sync.RWMutex
}

func NewLogStreamer(logFile string, filterLevel LogLevel) *LogStreamer {
	return &LogStreamer{
		logFile:     logFile,
		filterLevel: filterLevel,
		clients:     make(map[chan string]bool),
	}
}

func (ls *LogStreamer) AddClient() chan string {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	client := make(chan string, 10)
	ls.clients[client] = true
	log.Printf("Client connected. Total clients: %d", len(ls.clients))

	return client
}

func (ls *LogStreamer) RemoveClient(client chan string) {
	ls.mu.Lock()
	defer ls.mu.Unlock()

	if _, exists := ls.clients[client]; exists {
		delete(ls.clients, client)
		close(client)
		log.Printf("Client disconnected. Total clients: %d", len(ls.clients))
	}
}

func (ls *LogStreamer) Broadcast(line string) {
	ls.mu.RLock()
	defer ls.mu.RUnlock()

	for client := range ls.clients {
		select {
		case client <- line:
		default:
			log.Println("Client channel full, skipping message")
		}
	}
}

func (ls *LogStreamer) shouldIncludeLine(line string) bool {
	line = strings.TrimSpace(line)

	if line == "" {
		return false
	}

	switch ls.filterLevel {
	case ERROR:
		return strings.Contains(line, "ERROR")
	case WARN:
		return strings.Contains(line, "ERROR") || strings.Contains(line, "WARN")
	case INFO:
		return true
	default:
		return true
	}
}

func (ls *LogStreamer) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			log.Println("Log streaming stopped")
			return nil
		default:
			if err := ls.readAndStream(ctx); err != nil {
				log.Printf("Error streaming logs: %v, retrying...", err)
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func (ls *LogStreamer) readAndStream(ctx context.Context) error {
	file, err := os.Open(ls.logFile)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil
		default:
			line := scanner.Text()
			if ls.shouldIncludeLine(line) {
				ls.Broadcast(line)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading initial logs: %w", err)
	}

	log.Println("Watching for new log entries...")
	lastPos, _ := file.Seek(0, os.SEEK_CUR)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			time.Sleep(500 * time.Millisecond)

			stat, err := file.Stat()
			if err != nil {
				return fmt.Errorf("failed to stat file: %w", err)
			}

			if stat.Size() > lastPos {
				file.Seek(lastPos, os.SEEK_SET)
				scanner = bufio.NewScanner(file)

				for scanner.Scan() {
					line := scanner.Text()
					if ls.shouldIncludeLine(line) {
						ls.Broadcast(line)
					}
				}

				if err := scanner.Err(); err != nil {
					return err
				}

				lastPos, _ = file.Seek(0, os.SEEK_CUR)
			}
		}
	}
}

func (ls *LogStreamer) StreamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	client := ls.AddClient()
	defer ls.RemoveClient(client)

	fmt.Fprintf(w, "data: Connected to log stream (filter: %s)\n\n", ls.filterLevel)
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case line, ok := <-client:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", line)
			flusher.Flush()
		}
	}
}

func (ls *LogStreamer) StatsHandler(w http.ResponseWriter, r *http.Request) {
	ls.mu.RLock()
	clientCount := len(ls.clients)
	ls.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"connected_clients": %d, "filter_level": "%s", "log_file": "%s"}`,
		clientCount, ls.filterLevel, ls.logFile)
}

func main() {
	logFile := flag.String("log", "application.log", "Path to log file")
	port := flag.String("port", "8080", "HTTP server port")
	filter := flag.String("filter", "INFO", "Log level filter (ERROR, WARN, INFO)")
	flag.Parse()

	filterLevel := LogLevel(strings.ToUpper(*filter))
	if filterLevel != ERROR && filterLevel != WARN && filterLevel != INFO {
		log.Fatalf("Invalid filter level: %s. Use ERROR, WARN, or INFO", *filter)
	}

	streamer := NewLogStreamer(*logFile, filterLevel)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		if err := streamer.Start(ctx); err != nil {
			log.Printf("Log streaming error: %v", err)
		}
	}()

	http.HandleFunc("/stream", streamer.StreamHandler)
	http.HandleFunc("/stats", streamer.StatsHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	server := &http.Server{
		Addr:         ":" + *port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 0,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Starting log stream server on port %s", *port)
		log.Printf("Filter level: %s", filterLevel)
		log.Printf("Log file: %s", *logFile)
		log.Printf("Access the web interface at http://localhost:%s", *port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	cancel()
	log.Println("Server stopped")
}
