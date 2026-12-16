// Package keyring routes credentials through IrnBru on macOS and the native keyring elsewhere.
package keyring

import (
	"errors"
	"runtime"
	"time"

	"github.com/zalando/go-keyring"
)

var ErrNotFound = errors.New("secret not found in keyring")
var mockProvider bool

// Only the upstream keyring needs a watchdog. The IrnBru XPC call waits for
// a human decision and reports a disconnected helper itself.
const keyringTimeout = 5 * time.Minute

// SupportsWriteProbe reports whether a scratch write can check keyring access.
// On macOS the IrnBru broker treats every write as a credential save.
func SupportsWriteProbe() bool {
	return mockProvider || runtime.GOOS != "darwin"
}

type TimeoutError struct {
	message string
}

func (e *TimeoutError) Error() string {
	return e.message
}

// Set secret in keyring for user.
func Set(service, user, secret string) error {
	if runtime.GOOS == "darwin" && !mockProvider {
		return set(service, user, secret)
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)
		if mockProvider {
			ch <- keyring.Set(service, user, secret)
			return
		}
		ch <- set(service, user, secret)
	}()
	select {
	case err := <-ch:
		return err
	case <-time.After(keyringTimeout):
		return &TimeoutError{"timeout while trying to set secret in keyring"}
	}
}

// Get secret from keyring given service and user name.
func Get(service, user string) (string, error) {
	if runtime.GOOS == "darwin" && !mockProvider {
		return get(service, user)
	}

	ch := make(chan struct {
		val string
		err error
	}, 1)
	go func() {
		defer close(ch)
		var val string
		var err error
		if mockProvider {
			val, err = keyring.Get(service, user)
		} else {
			val, err = get(service, user)
		}
		ch <- struct {
			val string
			err error
		}{val, err}
	}()
	select {
	case res := <-ch:
		if errors.Is(res.err, keyring.ErrNotFound) {
			return "", ErrNotFound
		}
		return res.val, res.err
	case <-time.After(keyringTimeout):
		return "", &TimeoutError{"timeout while trying to get secret from keyring"}
	}
}

// Delete secret from keyring. It returns ErrNotFound when there is no such secret.
func Delete(service, user string) error {
	if runtime.GOOS == "darwin" && !mockProvider {
		return deleteSecret(service, user)
	}

	ch := make(chan error, 1)
	go func() {
		defer close(ch)
		if mockProvider {
			ch <- keyring.Delete(service, user)
			return
		}
		ch <- deleteSecret(service, user)
	}()
	select {
	case err := <-ch:
		if errors.Is(err, keyring.ErrNotFound) {
			return ErrNotFound
		}
		return err
	case <-time.After(keyringTimeout):
		return &TimeoutError{"timeout while trying to delete secret from keyring"}
	}
}

func MockInit() {
	mockProvider = true
	keyring.MockInit()
}

func MockInitWithError(err error) {
	mockProvider = true
	keyring.MockInitWithError(err)
}
