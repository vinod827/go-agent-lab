// Package mcp will hold the MCP (Model Context Protocol) server.
//
// MCP is JSON-RPC 2.0 over a transport (stdio first, HTTP later). A suggested
// order to build it in:
//
//  1. JSON-RPC message types: request, response, notification, error.
//  2. A stdio transport: read newline-delimited JSON from stdin, write to stdout.
//  3. The lifecycle: handle "initialize" and the "notifications/initialized" notification.
//  4. Tools: handle "tools/list" and "tools/call" (see the tools subpackage).
//  5. Optional: resources, prompts, and an HTTP transport.
//
// Spec: https://modelcontextprotocol.io/specification
package mcp
