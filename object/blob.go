package object

import "github.com/ikura-hamu/tgg/repository"

type GitBlob struct {
	blobData []byte
}

var _ GitObject = (*GitBlob)(nil)

func (b *GitBlob) format() string { return "blob" }

func (b *GitBlob) Serialize(_ *repository.GitRepository) ([]byte, error) {
	return b.blobData, nil
}

func (b *GitBlob) deserialize(data []byte) error {
	b.blobData = data
	return nil
}

func NewBlob(data []byte) *GitBlob {
	return &GitBlob{
		blobData: data,
	}
}
