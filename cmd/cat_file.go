package cmd

import (
	"encoding/hex"
	"flag"
	"fmt"

	"github.com/ikura-hamu/tgg/object"
	"github.com/ikura-hamu/tgg/repository"
)

func CatFileCmd(args []string) error {
	catFileFlag := flag.NewFlagSet("cat-file", flag.ExitOnError)

	err := catFileFlag.Parse(args)
	if err != nil {
		return fmt.Errorf("parse args: %w", err)
	}

	if catFileFlag.NArg() != 2 {
		return fmt.Errorf("invalid number of args")
	}

	objType, objName := catFileFlag.Arg(0), catFileFlag.Arg(1)

	repo, err := repository.FindRepository(".", true)
	if err != nil {
		return fmt.Errorf("find repository: %w", err)
	}

	if err := catFile(repo, objName, objType); err != nil {
		return err
	}

	return nil
}

func catFile(repo *repository.GitRepository, objName string, format string) error {
	objHex, err := hex.DecodeString(object.FindObject(repo, objName, format))
	if err != nil {
		return fmt.Errorf("decode object: %w", err)
	}
	obj, err := object.ReadObject(repo, object.Sha1Hash(objHex))
	if err != nil {
		return fmt.Errorf("read object: %w", err)
	}

	serialized, err := obj.Serialize(repo)
	if err != nil {
		return fmt.Errorf("serialize: %w", err)
	}
	fmt.Println(string(serialized))

	return nil
}
