package clipboard

import "errors"

var Unsupported = true

var errClipboardUnsupported = errors.New("clipboard access is unsupported in this build")

func ReadAll() (string, error) {
	return "", errClipboardUnsupported
}

func WriteAll(string) error {
	return errClipboardUnsupported
}
