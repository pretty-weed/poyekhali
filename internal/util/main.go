package util

import (
	"fmt"
	"os"

	logger "github.com/pretty-weed/poyekhali/log"
)

func FlushAndPanic(err error) {
	logger.Flush()
	panic(err)
}

func IsSameFile(path1, path2 string) (bool, error) {
	fi1, err := os.Stat(path1)
	if err != nil {
		return false, fmt.Errorf("error stating path1: %w", err)
	}

	fi2, err := os.Stat(path2)
	if err != nil {
		return false, fmt.Errorf("error stating path2: %w", err)
	}

	return os.SameFile(fi1, fi2), nil
}
