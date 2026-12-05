//go:build !darwin || ios

package selection

import "errors"

func selectedText() (string, error) { return "", errors.ErrUnsupported }
