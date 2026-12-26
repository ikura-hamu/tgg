package object

import "github.com/ikura-hamu/tgg/repository"

func FindObject(_ *repository.GitRepository, name string, _ string) string {
	return name
}
