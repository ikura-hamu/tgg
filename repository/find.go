package repository

import (
	"fmt"
	"path/filepath"

	"github.com/ikura-hamu/tgg/utils/pathutil"
)

func FindRepository(path string, required bool) (*GitRepository, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("abs path: %w", err)
	}

	worktree, found, err := findWorktree(absPath)
	if err != nil {
		return nil, fmt.Errorf("find worktree: %w", err)
	}
	if !found {
		if required {
			return nil, fmt.Errorf("repository not found")
		}
		return nil, nil // TODO: required=false が必要でないなら消す
	}

	repo, err := loadGitRepository(worktree)
	if err != nil {
		return nil, fmt.Errorf("load git repository: %w", err)
	}
	return repo, nil
}

// findWorktree は absPath から親ディレクトリへ再帰的に遡り、リポジトリのディレクトリを持つ最も近いパスを返す。
// 見つからない場合は found が false になる。absPath は絶対パスでなければならない。
func findWorktree(absPath string) (worktree string, found bool, err error) {
	isDir, err := pathutil.CheckPathIsDir(filepath.Join(absPath, TGG_REPOSITORY_PATH))
	if err != nil {
		return "", false, fmt.Errorf("check path is dir: %w", err)
	}
	if isDir {
		return absPath, true, nil
	}

	parent := filepath.Dir(absPath)
	if parent == absPath {
		return "", false, nil
	}

	return findWorktree(parent)
}
