# cacli

A REPL CLI for interacting with the Conversational Analytics API using natural language.

## Build

```bash
go build ./cmd/cacli
```

## Structure

- `app.go` -- `NewApp()`: Build cli.App
- `flags.go` -- `projectFlagDefs()`, `agentFlagDefs()`, `chatFlagDefs()`: CLI flag definitions
- `chat.go` -- REPL/one-shot: `runChat()`, `chatConfig`, `sendQuery()`
- `conversation.go` -- `runConversationList()`: List conversations
- `dump_context.go` -- `runDumpContext()`: Dump Data Agent context
- `agent.go` -- `runAgentCreate()`, `runAgentUpdate()`, `runAgentPublish()`: Create, update, and publish Data Agents
- `display.go` -- Message display: `printMessage()`, `writeKittyImage()`, `printFields()`, `renderVegaLite()`
- `cmd/cacli/cacli.go` -- Entry point
