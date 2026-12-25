// Command mcp-server is the entry point for the MCP (Model Context Protocol) server.
//
// Run it with:
//
//	go run ./cmd/mcp-server
package main

import (
	"log"
	"os"

	"github.com/vinod827/go-agent-lab/internal/config"
)

func main() {
	// MCP servers that speak over stdio must keep stdout clean for protocol
	// messages, so all logging goes to stderr.
	logger := log.New(os.Stderr, "[mcp-server] ", log.LstdFlags)

	cfg := config.Load()
	logger.Printf("starting %s v%s", cfg.ServerName, cfg.ServerVersion)

	// TODO: build the MCP server in internal/mcp and start it here.
	logger.Println("MCP server not implemented yet, exiting")
}
