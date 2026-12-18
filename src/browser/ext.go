package browser

import (
	"os"
	"path"

	"github.com/sag-enhanced/native-app/src/options"
	"github.com/sag-enhanced/native-app/src/pathguard"
)

func getExtensionList(options *options.Options, browser string) ([]string, error) {
	if err := pathguard.Component(browser); err != nil {
		return nil, err
	}
	ext, err := pathguard.Join(options.DataDirectory, "ext/"+browser)
	if err != nil {
		return nil, err
	}
	files, err := os.ReadDir(ext)
	extensions := []string{}
	if err != nil {
		return extensions, nil
	}
	for _, file := range files {
		if file.IsDir() {
			extensions = append(extensions, path.Join(ext, file.Name()))
		}
	}
	return extensions, nil
}
