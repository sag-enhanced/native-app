package browser

import (
	"context"
	"fmt"
	"net/url"
	"path"

	"github.com/sag-enhanced/native-app/src/options"
	"github.com/sag-enhanced/native-app/src/pathguard"
)

func RunBrowser(stop context.Context, options *options.Options, browserUrl string, browser string, proxy *url.URL, profileId int32) error {
	if err := pathguard.Component(browser); err != nil {
		return err
	}
	var err error

	profile, err := pathguard.Join(options.DataDirectory, path.Join("profiles", browser, fmt.Sprint(profileId)))
	if err != nil {
		return err
	}

	args := prepareArguments(profile, proxy)
	if extensions, err := getExtensionList(options, browser); err == nil {
		args = prepareExtensions(args, extensions)
	}
	args = append(args, browserUrl)

	exe := options.ForceBrowser
	if exe == "" {
		var err error
		exe, err = findBrowserBinary(browser)
		if err != nil {
			return err
		}
	}

	if options.ProxyBypassList != "" && options.ProxyBypassList != "-" && proxy != nil {
		args = append(args, "--proxy-bypass-list="+options.ProxyBypassList)
	}

	if options.Verbose {
		fmt.Println("Running browser with args", exe, args)
	}

	proc, err := launchBrowser(exe, args)
	if err != nil {
		return err
	}
	defer proc.Kill()

	processDone := make(chan struct{})
	go func() {
		proc.Wait()
		close(processDone)
	}()

	select {
	case <-stop.Done():
	case <-processDone:
	}

	return nil
}
