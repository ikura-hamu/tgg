package repository_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ikura-hamu/tgg/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFile(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		initialFiles   []string
		mkDir          bool
		paths          []string
		wantRelational string
		isErr          bool
		wantErr        error
	}{
		"パスを返す": {
			initialFiles:   []string{"a/b/c"},
			paths:          []string{"a", "b", "c"},
			wantRelational: "a/b/c",
		},
		"ディレクトリが存在しない場合": {
			paths:          []string{"a", "b", "c"},
			wantRelational: "a/b/c",
			isErr:          true,
		},
		"ディレクトリを作成する": {
			paths:          []string{"a", "b"},
			wantRelational: "a/b",
			mkDir:          true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			conf := &repository.Config{
				Core: struct{ Repositoryformatversion int }{
					Repositoryformatversion: 0,
				},
			}

			tmpDir := t.TempDir()

			gitDir := filepath.Join(tmpDir, ".tgg")
			err := os.Mkdir(gitDir, os.ModePerm)
			require.NoError(t, err)
			for _, file := range testCase.initialFiles {
				tmpFilePath := filepath.Join(gitDir, file)
				err := os.MkdirAll(filepath.Dir(tmpFilePath), os.ModePerm)
				require.NoError(t, err)
				_, err = os.Create(tmpFilePath)
				require.NoError(t, err)
			}

			repo, err := repository.NewGitRepository(tmpDir, conf)
			require.NoError(t, err)

			result, err := repo.File(testCase.mkDir, testCase.paths...)

			if testCase.isErr {
				if testCase.wantErr != nil {
					assert.ErrorIs(t, err, testCase.wantErr)
				} else {
					assert.Error(t, err)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, filepath.Join(gitDir, testCase.wantRelational), result)
			}
		})
	}
}
