package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ikura-hamu/tgg/object"
	"github.com/ikura-hamu/tgg/repository"
)

func HashObjectCmd(args []string) (err error) {
	hashObjectFlag := flag.NewFlagSet("hash-object", flag.ExitOnError)

	typeArg := hashObjectFlag.String("t", "blob", "Specify the type (blob, commit, tag, tree).")
	write := hashObjectFlag.Bool("w", false, "Actually write the object into the database")

	err = hashObjectFlag.Parse(args)
	if err != nil {
		return fmt.Errorf("parse args: %w", err)
	}

	paths := hashObjectFlag.Args()

	var repo *repository.GitRepository
	if write != nil && *write {
		repo, err = repository.FindRepository(".", true)
	}

	f, err := os.Open(paths[0])
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer func() {
		err = errors.Join(err, f.Close())
	}()

	sha, err := objectHash(f, *typeArg, repo)
	if err != nil {
		return err
	}

	fmt.Println(sha)
	return nil
}

func objectHash(f io.Reader, format string, repo *repository.GitRepository) (object.Sha1Hash, error) {
	data, err := io.ReadAll(f)
	if err != nil {
		return object.Sha1Hash{}, fmt.Errorf("read: %w", err)
	}

	var obj object.GitObject
	switch format {
	case "blob":
		obj = object.NewBlob(data)
	default:
		return object.Sha1Hash{}, fmt.Errorf("unknown format: %q", format)
	}

	return object.WriteObject(obj, repo)
}
