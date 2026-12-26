package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindWorktree(t *testing.T) {
	t.Parallel()

	// パスはすべて一時ディレクトリからの相対パス
	testCases := map[string]struct {
		dirs         []string
		files        []string
		path         string
		wantWorktree string
		wantFound    bool
	}{
		"指定したパスに.tggがある": {
			dirs:         []string{"repo/.tgg"},
			path:         "repo",
			wantWorktree: "repo",
			wantFound:    true,
		},
		"親を遡って見つける": {
			dirs:         []string{"repo/.tgg", "repo/a/b"},
			path:         "repo/a/b",
			wantWorktree: "repo",
			wantFound:    true,
		},
		"入れ子の場合は一番近いものを返す": {
			dirs:         []string{"repo/.tgg", "repo/inner/.tgg", "repo/inner/a"},
			path:         "repo/inner/a",
			wantWorktree: "repo/inner",
			wantFound:    true,
		},
		".tggがファイルの場合は無視して親を探す": {
			dirs:         []string{"repo/.tgg", "repo/a"},
			files:        []string{"repo/a/.tgg"},
			path:         "repo/a",
			wantWorktree: "repo",
			wantFound:    true,
		},
		"見つからない": {
			dirs:      []string{"a/b"},
			path:      "a/b",
			wantFound: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tmpDir := t.TempDir()
			for _, dir := range testCase.dirs {
				require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, dir), 0o755))
			}
			for _, file := range testCase.files {
				require.NoError(t, os.WriteFile(filepath.Join(tmpDir, file), nil, 0o644))
			}

			worktree, found, err := findWorktree(filepath.Join(tmpDir, testCase.path))

			require.NoError(t, err)
			assert.Equal(t, testCase.wantFound, found)
			if testCase.wantFound {
				assert.Equal(t, filepath.Join(tmpDir, testCase.wantWorktree), worktree)
			} else {
				assert.Empty(t, worktree)
			}
		})
	}
}
