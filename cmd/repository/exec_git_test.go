package repository

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gildas/go-logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitCloneArgs_AreNotInterpreted(t *testing.T) {
	assert.Equal(t,
		[]string{"clone", "--", "https://me@bitbucket.org/workspace/repo.git", "$(touch pwned); --upload-pack=x"},
		gitCloneArgs("workspace", "repo", "$(touch pwned); --upload-pack=x", "me"),
	)
}

func TestGitClone_DoesNotUseAShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake git is a shell script")
	}
	folder := t.TempDir()
	calls := filepath.Join(folder, "calls")
	pwned := filepath.Join(folder, "pwned")
	require.NoError(t, os.WriteFile(filepath.Join(folder, "git"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > '"+calls+"'\n"), 0700))
	t.Setenv("PATH", folder+":"+os.Getenv("PATH"))
	destination := "x; touch " + pwned + " $(touch " + pwned + ")"
	ctx := logger.Create("test", &logger.NilStream{}).ToContext(context.Background())
	require.NoError(t, GitClone(ctx, "workspace", "repo", destination, "me"))
	content, err := os.ReadFile(calls)
	require.NoError(t, err)
	assert.Equal(t, "clone\n--\nhttps://me@bitbucket.org/workspace/repo.git\n"+destination+"\n", string(content))
	assert.NoFileExists(t, pwned)
}
