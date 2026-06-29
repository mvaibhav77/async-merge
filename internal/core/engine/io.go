package engine

import (
	"fmt"
	"os"
)

func readMergeInputs(baseFile, localFile, masterFile string) (baseBytes, localBytes, masterBytes []byte, err error) {
	baseBytes, err = os.ReadFile(baseFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("read base file %s: %w", baseFile, err)
	}
	localBytes, err = os.ReadFile(localFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("read local file %s: %w", localFile, err)
	}
	masterBytes, err = os.ReadFile(masterFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("read master file %s: %w", masterFile, err)
	}
	return baseBytes, localBytes, masterBytes, nil
}
