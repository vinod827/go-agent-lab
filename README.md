# go-agent-lab

A learning repo for building an MCP (Model Context Protocol) server and AI agents in Go.

## Layout

```
cmd/
  mcp-server/   entry point for the MCP server
  agent/        entry point for the AI agent
internal/
  config/       settings loaded from environment variables
  mcp/          MCP server: JSON-RPC, transport, lifecycle (to build)
    tools/      tools the server exposes (to build)
  agent/        agent loop (to build, after the MCP server)
```

`internal/` packages can only be imported from inside this module.

## Commands

```
make run-mcp     # run the MCP server
make run-agent   # run the agent
make build       # build both into bin/
make test        # run tests
make fmt vet     # format and vet
```

## Configuration

| Variable             | Default        |
|----------------------|----------------|
| `MCP_SERVER_NAME`    | `go-agent-lab` |
| `MCP_SERVER_VERSION` | `0.1.0`        |

## Roadmap

1. MCP server over stdio: JSON-RPC types, `initialize`, `tools/list`, `tools/call`
2. A few tools
3. Agent that calls an LLM and uses the MCP server's tools
4. HTTP transport, resources and prompts
