package object

import (
	"compress/zlib"
	"crypto/sha1"
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/ikura-hamu/tgg/repository"
	"github.com/ikura-hamu/tgg/utils/pathutil"
)

func WriteObject(obj GitObject, repo *repository.GitRepository) (Sha1Hash, error) {
	data, err := obj.Serialize(repo)
	if err != nil {
		return Sha1Hash{}, fmt.Errorf("serialize: %w", err)
	}

	result := append([]byte(obj.format()), ' ')
	result = append(result, []byte(strconv.Itoa(len(data)))...)
	result = append(result, 0x00)
	result = append(result, data...)

	sha := Sha1Hash(sha1.Sum(result))

	if repo != nil {
		path, err := objectFilePath(repo, sha)
		if err != nil {
			return Sha1Hash{}, fmt.Errorf("create file: %w", err)
		}

		if exist, err := pathutil.CheckPathExists(path); err != nil {
			return Sha1Hash{}, fmt.Errorf("check path: %w", err)
		} else if !exist {
			if err := writeCompressed(path, result); err != nil {
				return Sha1Hash{}, fmt.Errorf("write object file: %w", err)
			}
		}
	}

	return sha, nil
}

// writeCompressed は data を zlib で圧縮して path に書き込む。
func writeCompressed(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	w := zlib.NewWriter(f)
	defer func() {
		// Close で残りのデータが書き出されるので、エラーを必ず返す
		err = errors.Join(err, w.Close())
	}()

	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}
