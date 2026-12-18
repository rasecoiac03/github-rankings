package gh

import (
	"errors"
	"net/http"

	"github.com/google/go-github/v93/github"
)

// ErrNotFound is a missing GitHub resource, such as a pull request that was deleted.
var ErrNotFound = errors.New("github: not found")

// IsNotFound reports whether err is a missing GitHub resource.
func IsNotFound(err error) bool {
	if errors.Is(err, ErrNotFound) {
		return true
	}
	var ghErr *github.ErrorResponse
	if errors.As(err, &ghErr) && ghErr.Response != nil && ghErr.Response.StatusCode == http.StatusNotFound {
		return true
	}
	return false
}
