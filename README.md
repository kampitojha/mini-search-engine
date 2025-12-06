# Mini Search Engine

A simple search engine project in Go using Gin, with crawling, indexing, and search capabilities.

## Features
- In-memory and persistent indexing (BadgerDB)
- Simple web UI
- Crawler for web pages (single and concurrent)
- Search API and HTML page
- Stats and debug routes

## Getting Started
1. Install Go (1.22+ recommended)
2. Run `go mod tidy` in the project root
3. Start the server:
   ```sh
   go run cmd/server/main.go
   ```
4. Visit:
   - `http://localhost:8080/health` (server status)
   - `http://localhost:8080/search` (search UI)
   - `http://localhost:8080/stats` (stats)
   - `http://localhost:8080/debug/docs` (debug docs)

## Folder Structure
See roadmap in `Crawler Engine.md` for details.
