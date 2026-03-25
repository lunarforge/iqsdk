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
	"io"
	"os"

	"github.com/lunarforge/iqsdk/batch"
	"github.com/lunarforge/iqsdk/llm"
	"github.com/lunarforge/iqsdk/sink"
	"github.com/lunarforge/iqsdk/source"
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

	spool, err := batch.New().
		Reader("input").
		Writer("output").
		FileExt(".txt").
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "batch: %v\n", err)
		os.Exit(1)
	}

	err = spool.ForEach(context.Background(), "/", func(ctx context.Context, key string, r io.Reader, w io.Writer) error {
		src, err := source.New().
			Files("input", key).
			Build()
		if err != nil {
			return fmt.Errorf("source %s: %w", key, err)
		}

		snk, err := sink.New().
			File(fmt.Sprintf("output/%s", key)).
			Build()
		if err != nil {
			return fmt.Errorf("sink %s: %w", key, err)
		}

		srv, err := worker.New().
			Runtime().
			Workflow("run.yml", chat, snk).
			Build()
		if err != nil {
			return fmt.Errorf("worker %s: %w", key, err)
		}
		defer srv.Close()

		if _, err := srv.Run(ctx, src, snk); err != nil {
			return fmt.Errorf("run %s: %w", key, err)
		}

		fmt.Fprintf(os.Stderr, "processed: %s\n", key)
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "batch: %v\n", err)
		os.Exit(1)
	}
}
