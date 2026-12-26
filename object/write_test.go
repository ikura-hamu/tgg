package object

import (
	"compress/zlib"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ikura-hamu/tgg/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeObject は決まった内容を返すテスト用の GitObject。
type fakeObject struct {
	fmt  string
	data []byte
	err  error
}

var _ GitObject = (*fakeObject)(nil)

func (o *fakeObject) serialize(*repository.GitRepository) ([]byte, error) { return o.data, o.err }
func (o *fakeObject) deserialize(any) error                               { return nil }
func (o *fakeObject) init()                                               {}
func (o *fakeObject) format() string                                      { return o.fmt }

func setupRepository(t *testing.T) (repo *repository.GitRepository, objectsDir string) {
	t.Helper()

	worktree := t.TempDir()
	gitDir := filepath.Join(worktree, ".tgg")
	require.NoError(t, os.Mkdir(gitDir, 0o755))
	repo, err := repository.NewGitRepository(worktree, &repository.Config{})
	require.NoError(t, err)

	return repo, filepath.Join(gitDir, "objects")
}

func readZlibFile(t *testing.T, path string) []byte {
	t.Helper()

	f, err := os.Open(path)
	require.NoError(t, err)
	defer func() { assert.NoError(t, f.Close()) }()

	r, err := zlib.NewReader(f)
	require.NoError(t, err)
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())

	return data
}

func TestWriteObject(t *testing.T) {
	t.Parallel()

	// wantSha は git hash-object --stdin で得た値
	testCases := map[string]struct {
		data     string
		wantSha  string
		wantFile string
		wantRaw  string
	}{
		"データがある": {
			data:     "hello\n",
			wantSha:  "ce013625030ba8dba906f756967f9e9ca394464a",
			wantFile: "ce/013625030ba8dba906f756967f9e9ca394464a",
			wantRaw:  "blob 6\x00hello\n",
		},
		"データが空": {
			data:     "",
			wantSha:  "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391",
			wantFile: "e6/9de29bb2d1d6434b8b29ae775ad8c2e48c5391",
			wantRaw:  "blob 0\x00",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			obj := &fakeObject{fmt: "blob", data: []byte(testCase.data)}

			t.Run("repoがnilならハッシュだけ返す", func(t *testing.T) {
				t.Parallel()

				sha, err := WriteObject(obj, nil)

				require.NoError(t, err)
				assert.Equal(t, testCase.wantSha, hex.EncodeToString(sha[:]))
			})

			t.Run("repoがあればファイルに書き込む", func(t *testing.T) {
				t.Parallel()

				repo, objectsDir := setupRepository(t)

				sha, err := WriteObject(obj, repo)

				require.NoError(t, err)
				assert.Equal(t, testCase.wantSha, hex.EncodeToString(sha[:]))
				raw := readZlibFile(t, filepath.Join(objectsDir, testCase.wantFile))
				assert.Equal(t, testCase.wantRaw, string(raw))
			})
		})
	}
}

func TestWriteObject_AlreadyExists(t *testing.T) {
	t.Parallel()

	repo, objectsDir := setupRepository(t)
	path := filepath.Join(objectsDir, "ce", "013625030ba8dba906f756967f9e9ca394464a")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("existing"), 0o644))

	sha, err := WriteObject(&fakeObject{fmt: "blob", data: []byte("hello\n")}, repo)

	require.NoError(t, err)
	assert.Equal(t, "ce013625030ba8dba906f756967f9e9ca394464a", hex.EncodeToString(sha[:]))
	// 既存のファイルを書き換えず、別の場所にも書いていないことを確認する
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "existing", string(content))
	entries, err := os.ReadDir(objectsDir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestWriteObject_SerializeError(t *testing.T) {
	t.Parallel()

	repo, objectsDir := setupRepository(t)
	wantErr := errors.New("serialize error")

	sha, err := WriteObject(&fakeObject{fmt: "blob", err: wantErr}, repo)

	assert.ErrorIs(t, err, wantErr)
	assert.Equal(t, Sha1Hash{}, sha)
	assert.NoDirExists(t, objectsDir)
}
