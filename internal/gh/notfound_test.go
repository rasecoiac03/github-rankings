package gh

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/go-github/v93/github"
)

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(ErrNotFound) {
		t.Fatal("sentinel")
	}
	err := &github.ErrorResponse{Response: &http.Response{StatusCode: http.StatusNotFound}}
	if !IsNotFound(err) {
		t.Fatal("status 404")
	}
	other := &github.ErrorResponse{Response: &http.Response{StatusCode: http.StatusForbidden}}
	if IsNotFound(other) || IsNotFound(errors.New("boom")) {
		t.Fatal("other errors")
	}
}
