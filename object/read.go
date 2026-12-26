package object

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/ikura-hamu/tgg/repository"
	"github.com/ikura-hamu/tgg/utils/pathutil"
)

// ErrObjectNotFound は指定したハッシュのオブジェクトが存在しないことを表す。
var ErrObjectNotFound = errors.New("object not found")

// ReadObject は sha のオブジェクトを読み込む。存在しない場合は ErrObjectNotFound を返す。
func ReadObject(repo *repository.GitRepository, sha Sha1Hash) (obj GitObject, err error) {
	path, err := objectFilePath(repo, sha)
	if err != nil {
		return nil, fmt.Errorf("create object file: %w", err)
	}

	if isFile, err := pathutil.CheckPathIsFile(path); err != nil {
		return nil, fmt.Errorf("check object path: %w", err)
	} else if !isFile {
		return nil, fmt.Errorf("%w: %s", ErrObjectNotFound, sha)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open object file: %w", err)
	}
	defer func() {
		closeErr := f.Close()
		if closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	zlibReader, err := zlib.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("create zlib reader: %w", err)
	}
	defer func() {
		closeErr := zlibReader.Close()
		if closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	rawData, err := io.ReadAll(zlibReader)
	if err != nil {
		return nil, fmt.Errorf("read all zlib data: %w", err)
	}

	format, rawData, found := bytes.Cut(rawData, []byte{' '})
	if !found {
		return nil, fmt.Errorf("' ' not found in object")
	}

	sizeBytes, rawData, found := bytes.Cut(rawData, []byte{0x00})
	if !found {
		return nil, fmt.Errorf("null byte not found in object")
	}

	size, err := strconv.Atoi(string(sizeBytes))
	if err != nil {
		return nil, fmt.Errorf("convert size to int: %w", err)
	}

	if size != len(rawData) {
		return nil, fmt.Errorf("malformed object %s: bad length", sha)
	}

	switch string(format) {
	case "blob":
		return NewBlob(rawData), nil
	case "commit", "tree", "tag":
		return nil, fmt.Errorf("object type %q is not implemented", format) // TODO: 実装
	default:
		return nil, fmt.Errorf("unknown object type: %s", format)
	}
}
