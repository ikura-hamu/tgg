package repository

import (
	"fmt"
	"os"
	"path/filepath"
)

type GitRepository struct {
	worktree string
	gitDir   string
	conf     *Config
}

const TGG_REPOSITORY_PATH = ".tgg"

func loadGitRepository(worktree string) (*GitRepository, error) {
	conf, err := ParseConfig(filepath.Join(worktree, TGG_REPOSITORY_PATH))
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return NewGitRepository(worktree, conf)
}

func NewGitRepository(worktree string, conf *Config) (*GitRepository, error) {
	gitDir := filepath.Join(worktree, TGG_REPOSITORY_PATH)
	if fileInfo, err := os.Stat(gitDir); err != nil {
		return nil, fmt.Errorf("stat git dir: %w", err)
	} else if !fileInfo.IsDir() {
		return nil, fmt.Errorf("gitDir %q is not dir", gitDir)
	}

	if conf.Core.Repositoryformatversion != 0 {
		return nil, fmt.Errorf("unsupported repositoryformatversion: %d", conf.Core.Repositoryformatversion)
	}

	return &GitRepository{
		worktree: worktree,
		gitDir:   gitDir,
		conf:     conf,
	}, nil
}

func (r *GitRepository) Path(paths ...string) string {
	newPaths := make([]string, 0, len(paths)+1)
	newPaths = append(newPaths, r.gitDir)
	newPaths = append(newPaths, paths...)
	return filepath.Join(newPaths...)
}

// Dir は git リポジトリ以下のディレクトリのパスを返す。
// mkDir を指定すると、そのディレクトリパスまでのディレクトリを作成する。
func (r *GitRepository) Dir(mkDir bool, path ...string) (string, error) {
	dirPath := r.Path(filepath.Join(path...))

	if fileInfo, err := os.Stat(dirPath); os.IsNotExist(err) {
		if mkDir {
			err := os.MkdirAll(dirPath, os.ModePerm)
			if err != nil {
				return "", fmt.Errorf("create dir: %w", err)
			}

			return dirPath, nil
		}
		return "", fmt.Errorf("dir %q does not exist", dirPath)
	} else if err != nil {
		return "", fmt.Errorf("stat dir: %w", err)
	} else {
		if !fileInfo.IsDir() {
			return "", fmt.Errorf("path %q is not a dir", dirPath)
		}

		return dirPath, nil
	}
}

// File は git リポジトリ以下のファイルのパスを返す。
// mkDir を指定すると、そのファイルパスまでのディレクトリを作成する。
func (r *GitRepository) File(mkDir bool, paths ...string) (string, error) {
	if _, err := r.Dir(mkDir, paths[:len(paths)-1]...); err != nil {
		return "", fmt.Errorf("check dir: %w", err)
	}

	return r.Path(paths...), nil
}
