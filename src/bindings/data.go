package bindings

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"

	"github.com/sag-enhanced/native-app/src/pathguard"
)

func (b *Bindings) Get(key string) (string, error) {
	filenameNew, err := b.fm.GetFilename(key)
	if err != nil {
		return "", err
	}
	data, err := b.fm.ReadFile(filenameNew)
	if err == nil {
		return string(data), nil
	}

	// fallback to old file (pre b7)
	filenameOld, err := pathguard.Join(b.options.DataDirectory, key+".dat")
	if err != nil {
		return "", err
	}
	data, err = os.ReadFile(filenameOld)
	if err != nil {
		return "", err
	}
	reader := flate.NewReader(bytes.NewReader(data))
	decompressed, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	err = b.fm.WriteFile(filenameNew, decompressed, false)
	if err == nil {
		os.Remove(filenameOld)
	} else {
		fmt.Println("Failed to write decompressed data to new file", filenameNew)
	}
	return string(decompressed), nil
}

func (b *Bindings) Set(key string, value string) error {
	filename, err := b.fm.GetFilename(key)
	if err != nil {
		return err
	}
	return b.fm.WriteFile(filename, []byte(value), false)
}
