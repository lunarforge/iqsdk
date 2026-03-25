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

	"github.com/lunarforge/iqsdk"
	"github.com/lunarforge/iqsdk/llm"
	"github.com/lunarforge/iqsdk/sink"
	"github.com/lunarforge/iqsdk/source"
)

func main() {
	chat, err := llm.New().
		Profile("default", "").
		Build()
	if err != nil {
		fmt.Fprintf(os.Stderr, "llm: %v\n", err)
		os.Exit(1)
	}

	src, err := source.New().
		Files(".", "input.json").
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

	if _, err := iqsdk.Run(context.Background(), "run.yml", chat, src, snk); err != nil {
		fmt.Fprintf(os.Stderr, "run: %v\n", err)
		os.Exit(1)
	}
}
