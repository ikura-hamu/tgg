package repository_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ikura-hamu/tgg/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRepository(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		setup func(t *testing.T, worktree string)
	}{
		"worktreeが空": {
			setup: func(t *testing.T, worktree string) {
				require.NoError(t, os.Mkdir(worktree, 0o755))
			},
		},
		"worktreeが存在しない": {
			setup: func(t *testing.T, worktree string) {},
		},
		"空の.tggが既にある": {
			setup: func(t *testing.T, worktree string) {
				require.NoError(t, os.MkdirAll(filepath.Join(worktree, repository.TGG_REPOSITORY_PATH), 0o755))
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			worktree := filepath.Join(t.TempDir(), "repo")
			testCase.setup(t, worktree)

			require.NoError(t, repository.CreateRepository(worktree))

			gitDir := filepath.Join(worktree, repository.TGG_REPOSITORY_PATH)
			for _, dir := range []string{"branches", "objects", "refs/tags", "refs/heads"} {
				assert.DirExists(t, filepath.Join(gitDir, dir))
			}
			assert.FileExists(t, filepath.Join(gitDir, "description"))

			head, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
			require.NoError(t, err)
			assert.Equal(t, "ref: refs/heads/main\n", string(head))

			// 作ったリポジトリを開けることを確認する
			conf, err := repository.ParseConfig(gitDir)
			require.NoError(t, err)
			require.NotNil(t, conf.Core)
			_, err = repository.NewGitRepository(worktree, conf)
			require.NoError(t, err)
		})
	}
}

func TestCreateRepository_Error(t *testing.T) {
	t.Parallel()

	t.Run("worktreeがファイル", func(t *testing.T) {
		t.Parallel()

		worktree := filepath.Join(t.TempDir(), "repo")
		require.NoError(t, os.WriteFile(worktree, nil, 0o644))

		assert.Error(t, repository.CreateRepository(worktree))
	})

	t.Run(".tggが空でない", func(t *testing.T) {
		t.Parallel()

		worktree := t.TempDir()
		require.NoError(t, repository.CreateRepository(worktree))
		headPath := filepath.Join(worktree, repository.TGG_REPOSITORY_PATH, "HEAD")
		require.NoError(t, os.WriteFile(headPath, []byte("changed"), 0o644))

		assert.Error(t, repository.CreateRepository(worktree))

		// 既存の中身を上書きしていないことを確認する
		head, err := os.ReadFile(headPath)
		require.NoError(t, err)
		assert.Equal(t, "changed", string(head))
	})
}
