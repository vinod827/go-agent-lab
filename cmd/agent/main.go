// Command agent is the entry point for the AI agent that will use the MCP server's tools.
//
// Run it with:
//
//	go run ./cmd/agent
package main

import (
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stderr, "[agent] ", log.LstdFlags)

	// TODO: build the agent in internal/agent and start it here.
	logger.Println("agent not implemented yet, exiting")
}
