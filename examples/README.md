# iqsdk Examples

These examples demonstrate how to use the iqsdk Go SDK to build and run LLM-powered workflows programmatically.

## Prerequisites

1. Configure an LLM profile in `~/.iqrc`:
   ```
   machine iq
     provider provider:bedrock/foundation/converse
     model us.anthropic.claude-3-7-sonnet-20250219-v1:0
     region us-west-2
   ```

2. Ensure your cloud credentials are configured (e.g., AWS credentials for Bedrock).

## Examples

| # | Directory | Description | Key APIs |
|---|-----------|-------------|----------|
| 1 | `01_simple_run/` | Minimal workflow — load YAML and run | `iqsdk.Run()`, `llm.New()`, `source.New()`, `sink.New()` |
| 2 | `02_chain/` | Multi-step chain with state passing | `output:` fields, `{{.steps.*}}` templates |
| 3 | `03_routing/` | Conditional routing with CEL expressions | `switch`/`when`/`default` in workflow YAML |
| 4 | `04_foreach/` | Array iteration and aggregation | `foreach:` with `job` reference |
| 5 | `05_worker/` | Worker builder with progress reporting | `worker.New()`, `progress.New()` |
| 6 | `06_mcp_server/` | Expose workflow as MCP tool | `mcp.New()`, `schema:` in workflow YAML |
| 7 | `07_batch/` | Batch processing multiple files | `batch.New()`, `spool.ForEach()` |

## Running

Each example is a standalone Go program. Run from the example directory:

```bash
cd examples/01_simple_run
go run .
```

For the MCP server example (06), the process runs as a stdio transport server — connect to it with an MCP client.

For the batch example (07), create an `output/` directory first:

```bash
cd examples/07_batch
mkdir -p output
go run .
```
