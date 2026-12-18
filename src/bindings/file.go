package bindings

import (
	"encoding/base64"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/sag-enhanced/native-app/src/pathguard"
)

func (b *Bindings) FsReadFile(filename string) (string, error) {
	path, err := b.fsValidateFilename(filename)
	if err != nil {
		return "", err
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	if utf8.Valid(content) {
		return string(content), nil
	}
	return "data:;base64," + base64.StdEncoding.EncodeToString(content), nil
}

func (b *Bindings) FsWriteFile(filename string, content string) error {
	path, err := b.fsValidateFilename(filename)
	if err != nil {
		return err
	}

	if strings.HasPrefix(content, "data:") {
		decoded, err := base64.StdEncoding.DecodeString(strings.SplitN(content, ",", 2)[1])
		if err != nil {
			return err
		}
		content = string(decoded)
	}

	return os.WriteFile(path, []byte(content), 0644)
}

func (b *Bindings) FsDeleteFile(filename string) error {
	path, err := b.fsValidateFilename(filename)
	if err != nil {
		return err
	}

	return os.Remove(path)
}

func (b *Bindings) FsListFiles(dirname string) ([]string, error) {
	path, err := b.fsValidateFilename(dirname)
	if err != nil {
		return nil, err
	}

	files, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var result []string
	for _, file := range files {
		result = append(result, file.Name())
	}
	return result, nil
}

func (b *Bindings) FsMkdir(dirname string) error {
	path, err := b.fsValidateFilename(dirname)
	if err != nil {
		return err
	}

	return os.MkdirAll(path, 0755)
}

func (b *Bindings) fsValidateFilename(filename string) (string, error) {
	if err := pathguard.Relative(filename); err != nil {
		return "", err
	}
	if filename == "." {
		return pathguard.Join(b.options.DataDirectory, "files")
	}
	return pathguard.Join(b.options.DataDirectory, "files/"+filename)
}
