package object

import (
	"bytes"
	"compress/zlib"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compress は data を zlib で圧縮する。
func compress(t *testing.T, data string) []byte {
	t.Helper()

	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	_, err := w.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, w.Close())

	return buf.Bytes()
}

// writeObjectFile は content をそのままオブジェクトのファイルとして置く。
// WriteObject の不具合に影響されないよう、WriteObject は使わない。
func writeObjectFile(t *testing.T, objectsDir string, file string, content []byte) {
	t.Helper()

	path := filepath.Join(objectsDir, file)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, content, 0o644))
}

func TestReadObject_Blob(t *testing.T) {
	t.Parallel()

	// sha と file は git hash-object --stdin で得た値
	testCases := map[string]struct {
		sha      Sha1Hash
		file     string
		raw      string
		wantData string
	}{
		"データがある": {
			sha: Sha1Hash{
				0xce, 0x01, 0x36, 0x25, 0x03, 0x0b, 0xa8, 0xdb, 0xa9, 0x06,
				0xf7, 0x56, 0x96, 0x7f, 0x9e, 0x9c, 0xa3, 0x94, 0x46, 0x4a,
			},
			file:     "ce/013625030ba8dba906f756967f9e9ca394464a",
			raw:      "blob 6\x00hello\n",
			wantData: "hello\n",
		},
		"データが空": {
			sha: Sha1Hash{
				0xe6, 0x9d, 0xe2, 0x9b, 0xb2, 0xd1, 0xd6, 0x43, 0x4b, 0x8b,
				0x29, 0xae, 0x77, 0x5a, 0xd8, 0xc2, 0xe4, 0x8c, 0x53, 0x91,
			},
			file:     "e6/9de29bb2d1d6434b8b29ae775ad8c2e48c5391",
			raw:      "blob 0\x00",
			wantData: "",
		},
		"データに空白やNUL、UTF-8でないバイトを含む": {
			sha: Sha1Hash{
				0xa1, 0x0e, 0x09, 0xbc, 0xbd, 0x1f, 0x0e, 0xae, 0x83, 0x53,
				0x6a, 0xa3, 0xe5, 0x9e, 0xd2, 0xc4, 0xa9, 0x2a, 0xd6, 0x24,
			},
			file:     "a1/0e09bcbd1f0eae83536aa3e59ed2c4a92ad624",
			raw:      "blob 7\x00a b\x00c\n\xff",
			wantData: "a b\x00c\n\xff",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo, objectsDir := setupRepository(t)
			writeObjectFile(t, objectsDir, testCase.file, compress(t, testCase.raw))

			obj, err := ReadObject(repo, testCase.sha)

			require.NoError(t, err)
			blob, ok := obj.(*GitBlob)
			require.True(t, ok, "GitBlob ではなく %T が返った", obj)
			assert.Equal(t, testCase.wantData, string(blob.blobData))
		})
	}
}

func TestReadObject_NotFound(t *testing.T) {
	t.Parallel()

	repo, _ := setupRepository(t)

	obj, err := ReadObject(repo, Sha1Hash{})

	assert.ErrorIs(t, err, ErrObjectNotFound)
	assert.Nil(t, obj)
}

func TestReadObject_Malformed(t *testing.T) {
	t.Parallel()

	valid := compress(t, "blob 6\x00hello\n")

	testCases := map[string][]byte{
		"ファイルが空":        {},
		"zlib形式でない":     []byte("blob 6\x00hello\n"),
		"zlibが途中で切れている": valid[:len(valid)-5],
		"空白がない":         compress(t, "blob"),
		"NULがない":        compress(t, "blob 6hello\n"),
		"サイズが数値でない":     compress(t, "blob x\x00hello\n"),
		"サイズが実際より小さい":   compress(t, "blob 5\x00hello\n"),
		"サイズが実際より大きい":   compress(t, "blob 7\x00hello\n"),
		"未知の形式":         compress(t, "unknown 6\x00hello\n"),
	}

	for name, content := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			repo, objectsDir := setupRepository(t)
			writeObjectFile(t, objectsDir, "00/00000000000000000000000000000000000000", content)

			obj, err := ReadObject(repo, Sha1Hash{})

			assert.Error(t, err)
			assert.Nil(t, obj)
		})
	}
}
