package object

import (
	"encoding/hex"

	"github.com/ikura-hamu/tgg/repository"
)

type GitObject interface {
	serialize(*repository.GitRepository) ([]byte, error)
	deserialize(any) error
	init()
	format() string
}

type Sha1Hash [20]byte

// String はハッシュを40文字の16進数で返す。
func (h Sha1Hash) String() string {
	return hex.EncodeToString(h[:])
}

// objectFilePath はオブジェクトの保存先 objects/xx/yyyy... のパスを返す。
// xx はハッシュの16進数表記の先頭2文字、yyyy... は残りの38文字。
func objectFilePath(repo *repository.GitRepository, sha Sha1Hash) (string, error) {
	hexSha := sha.String()
	return repo.File(true, "objects", hexSha[:2], hexSha[2:])
}
