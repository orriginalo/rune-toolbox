//go:build !windows

package updates

import (
	"errors"
)

func Protect([]byte) ([]byte, error) {
	return nil, errors.New("DPAPI key backup requires Windows")
}
func Unprotect([]byte) ([]byte, error) {
	return nil, errors.New("DPAPI key backup requires the original Windows account")
}
