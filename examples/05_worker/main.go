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
	"github.com/lunarforge/iqsdk/progress"
	"github.com/lunarforge/iqsdk/sink"
	"github.com/lunarforge/iqsdk/source"
	"github.com/lunarforge/iqsdk/worker"
)

func main() {
	reporter := progress.New(false)

	chat, err := llm.New().
		Profile("default", "").
		Reporter(reporter).
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "llm: %v\n", err)
		os.Exit(1)
	}

	src, err := source.New().
		Files(".", "input.txt").
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "source: %v\n", err)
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
		Concurrency(2).
		Reporter(reporter).
		Runtime().
		Workflow("run.yml", chat, snk).
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "worker: %v\n", err)
		os.Exit(1)
	}
	defer srv.Close()

	if _, err := srv.Run(context.Background(), src, snk); err != nil {
		fmt.Fprintf(os.Stderr, "run: %v\n", err)
		os.Exit(1)
	}
}
