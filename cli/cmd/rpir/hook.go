package main

import (
	"io"

	"github.com/kentra-io/kentra-rpir/cli/internal/hook"
)

func cmdHook(kind string, stdin io.Reader) { _ = hook.Handle(kind, stdin) }
