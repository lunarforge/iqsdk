# iqsdk

A Go SDK for embedding LLM-powered workflows into your programs. Extracted from [`iq`](https://github.com/fogfish/iq) — exposes the workflow engine, I/O pipeline, and LLM builder as importable packages so other Go programs can run YAML-defined LLM workflows without depending on the `iq` CLI.

```
go get github.com/lunarforge/iqsdk
```

## Overview

`iqsdk` provides three layers:

| Layer | Package | Purpose |
|-------|---------|---------|
| Workflow engine | `blueprint/` | Parse YAML/Markdown → compile → execute agent state machine |
| I/O pipeline | `iosystem/` | Monadic Source → \[Processors\] → Sink pipeline |
| Service builders | `llm/`, `worker/`, `source/`, `sink/`, `batch/`, `mcp/` | Builder-pattern helpers that wire components together |

Workflows are defined as YAML files with named jobs and steps that reference Markdown prompt files:

```yaml
name: summarize
jobs:
  main:
    steps:
      - uses: prompts/summarize.md
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/lunarforge/iqsdk"
    "github.com/lunarforge/iqsdk/llm"
    "github.com/lunarforge/iqsdk/source"
    "github.com/lunarforge/iqsdk/sink"
)

func main() {
    chat, err := llm.New().Profile("default", "").Build()
    if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

    src, err := source.New().Files(".", "input.txt").Build()
    if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

    snk, err := sink.New().Stdout(true).Build()
    if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }

    if _, err := iqsdk.Run(context.Background(), "run.yml", chat, src, snk); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
```

## Examples

| Example | Description |
|---------|-------------|
| [`01_simple_run`](examples/01_simple_run/) | Single-step prompt workflow |
| [`02_chain`](examples/02_chain/) | Multi-step chained prompts |
| [`03_routing`](examples/03_routing/) | CEL-expression-based conditional routing |
| [`04_foreach`](examples/04_foreach/) | Iteration over structured input |
| [`05_worker`](examples/05_worker/) | Worker builder with progress reporting |
| [`06_mcp_server`](examples/06_mcp_server/) | Expose workflow as an MCP server |
| [`07_batch`](examples/07_batch/) | Batch processing with async results |

## LLM Providers

The `llm` package uses [`github.com/kshard/chatter`](https://github.com/kshard/chatter) for provider abstraction. Supported providers: OpenAI, AWS Bedrock, Google Vertex AI. Provider selection is driven by configuration profiles.

## Building

```bash
go build ./...
go test -v ./...
staticcheck ./...
```

## Attribution

`iqsdk` is a derived work from [`iq`](https://github.com/fogfish/iq) by [Dmitry Kolesnikov (fogfish)](https://github.com/fogfish), used under the MIT license. The original `iq` CLI and its `internal/` packages remain unchanged in the upstream repository; this SDK exposes the same functionality as importable Go packages.

## License

MIT — see [LICENSE](LICENSE).
