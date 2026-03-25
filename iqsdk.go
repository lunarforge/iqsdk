//
// Copyright (C) 2025 Dmitry Kolesnikov
//
// This file may be modified and distributed under the terms
// of the MIT license.  See the LICENSE file for details.
// https://github.com/lunarforge/iqsdk
//

package iqsdk

import (
	"context"

	"github.com/kshard/chatter"
	"github.com/lunarforge/iqsdk/iosystem"
	"github.com/lunarforge/iqsdk/iosystem/conduit"
	"github.com/lunarforge/iqsdk/worker"
)

// Run loads a workflow YAML file and executes it with the given LLM, source, and sink.
func Run(ctx context.Context, workflowFile string, llm chatter.Chatter, src iosystem.Source, snk iosystem.Sink) (*conduit.Stats, error) {
	srv, err := worker.New().
		Runtime().
		Workflow(workflowFile, llm, snk).
		Build()
	if err != nil {
		return nil, err
	}
	defer srv.Close()

	return srv.Run(ctx, src, snk)
}
