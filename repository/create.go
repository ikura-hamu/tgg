package repository

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ikura-hamu/tgg/utils/pathutil"
	"unknwon.dev/ini/v2"
)

func CreateRepository(path string) error {
	conf := defaultConfig()
	repo := &GitRepository{
		worktree: path,
		gitDir:   filepath.Join(path, TGG_REPOSITORY_PATH),
		conf:     conf,
	}

	if exist, err := pathutil.CheckPathExists(repo.worktree); exist {
		if isDir, err := pathutil.CheckPathIsDir(repo.worktree); err == nil && !isDir {
			return fmt.Errorf("%q is not a directory", repo.worktree)
		} else if err != nil {
			return fmt.Errorf("path is dir: %w", err)
		}

		gitDirExist, err := pathutil.CheckPathExists(repo.gitDir)
		if err != nil {
			return fmt.Errorf("gitDir path exist: %w", err)
		}
		if gitDirExist {
			files, err := os.ReadDir(repo.gitDir)
			if err != nil {
				return fmt.Errorf("read git dir: %w", err)
			}
			if len(files) > 0 {
				return fmt.Errorf("%q is not empty", path)
			}
		}
	} else if err != nil {
		return fmt.Errorf("check repo worktree exists: %w", err)
	} else {
		err := os.MkdirAll(repo.worktree, os.ModePerm)
		if err != nil {
			return fmt.Errorf("mkdir worktree: %w", err)
		}
	}

	dirs := [][]string{
		{"branches"},
		{"objects"},
		{"refs", "tags"},
		{"refs", "heads"},
	}
	for _, d := range dirs {
		_, err := repo.Dir(true, d...)
		if err != nil {
			return fmt.Errorf("create dir: %w", err)
		}
	}

	descFilePath, err := repo.File(false, "description")
	if err != nil {
		return fmt.Errorf("description file: %w", err)
	}
	err = os.WriteFile(descFilePath,
		[]byte("Unnamed repository; edit this file 'description' to name the repository.\n"), 0644)
	if err != nil {
		return fmt.Errorf("write description file: %w", err)
	}

	headFilePath, err := repo.File(false, "HEAD")
	if err != nil {
		return fmt.Errorf("head file: %w", err)
	}
	err = os.WriteFile(headFilePath,
		[]byte("ref: refs/heads/main\n"), 0644)
	if err != nil {
		return fmt.Errorf("write head file: %w", err)
	}

	configFilePath, err := repo.File(false, "config")
	if err != nil {
		return fmt.Errorf("config file: %w", err)
	}
	f := ini.Empty()
	err = f.ReflectFrom(defaultConfig())
	if err != nil {
		return fmt.Errorf("reflect config: %w", err)
	}
	err = f.SaveTo(configFilePath)
	if err != nil {
		return fmt.Errorf("save config file: %w", err)
	}

	return nil
}
