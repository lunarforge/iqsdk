//
// Copyright (C) 2025 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/lunarforge/iqsdk
//

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/lunarforge/iqsdk/llm"
	sdkmcp "github.com/lunarforge/iqsdk/mcp"
	"github.com/lunarforge/iqsdk/sink"
	"github.com/lunarforge/iqsdk/worker"
)

func main() {
	chat, err := llm.New().
		Profile("default", "").
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "llm: %v\n", err)
		os.Exit(1)
	}

	snk, err := sink.New().
		Stdout(true).
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "sink: %v\n", err)
		os.Exit(1)
	}

	srv, err := worker.New().
		Runtime().
		Workflow("run.yml", chat, snk).
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "worker: %v\n", err)
		os.Exit(1)
	}
	defer srv.Close()

	mcpSrv, err := sdkmcp.New().
		Server("greeter").
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "mcp: %v\n", err)
		os.Exit(1)
	}

	if err := mcpSrv.Run(context.Background(), srv.Conduit); err != nil {
		fmt.Fprintf(os.Stderr, "serve: %v\n", err)
		os.Exit(1)
	}
}
