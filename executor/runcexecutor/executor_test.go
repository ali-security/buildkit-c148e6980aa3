//go:build linux
// +build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRuncRunInvalidContainerID(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "executor")
	require.NoError(t, os.MkdirAll(root, 0o711))

	w := &runcExecutor{
		root:    root,
		running: make(map[string]chan error),
	}
	for _, id := range []string{"../escape", "..", "a/b"} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
		require.Empty(t, w.running)
	}
	_, err := os.Stat(filepath.Join(base, "escape"))
	require.True(t, os.IsNotExist(err))
}
