# cacli

A REPL CLI for interacting with the Conversational Analytics API using natural language.

## Requirements

- Go 1.25.6+
- GCP project
- `vl-convert` (optional, required for chart rendering): `cargo install vl-convert --locked`

## Build

```bash
go build ./cmd/cacli
```

## Usage

### REPL / One-shot mode

```bash
./cacli --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID>
./cacli --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID> "query"
```

#### Flags

- `--project` (required): GCP project ID
- `--agent-id` (required unless `--inline-context` is specified): Data Agent ID
- `--location` (default: `global`): GCP location
- `--published`: Use published context (default is staging)
- `--inline-context`: Path to inline context JSON file
- `--conversation`: Conversation ID to resume

### conversation list

```bash
./cacli conversation list --project=<GCP_PROJECT_ID>
```

### dump-context

```bash
./cacli dump-context --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID>
```

### agent create

```bash
./cacli agent create --project=<GCP_PROJECT_ID> --display-name="My Agent" --context=context.json
./cacli agent create --project=<GCP_PROJECT_ID> --display-name="My Agent" --context=-
```

#### Flags

- `--project` (required): GCP project ID
- `--location` (default: `global`): GCP location
- `--agent-id`: Data Agent ID (auto-generated if omitted)
- `--display-name` (required): Agent display name
- `--description`: Agent description
- `--context` (required): Path to context JSON file (`-` for stdin)

### agent update

```bash
./cacli agent update --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID> --context=context.json
./cacli agent update --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID> --display-name="New Name"
```

#### Flags

- `--project` (required): GCP project ID
- `--location` (default: `global`): GCP location
- `--agent-id` (required): Data Agent ID to update
- `--display-name`: Agent display name (updated only when specified)
- `--description`: Agent description (updated only when specified)
- `--context`: Path to context JSON file (`-` for stdin, updated only when specified)

### agent publish

```bash
./cacli agent publish --project=<GCP_PROJECT_ID> --agent-id=<DATA_AGENT_ID>
```

#### Flags

- `--project` (required): GCP project ID
- `--location` (default: `global`): GCP location
- `--agent-id` (required): Data Agent ID to publish
