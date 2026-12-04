package gozillow

import (
	"errors"
	"testing"

	azuretls "github.com/Noooste/azuretls-client"
)

func TestCheckZillowResponseDetectsBlockedStatus(t *testing.T) {
	err := checkZillowResponse(&azuretls.Response{
		StatusCode: 403,
		Body:       []byte("<title>px-captcha</title>"),
	})
	if !errors.Is(err, ErrZillowBlocked) {
		t.Fatalf("expected ErrZillowBlocked, got %v", err)
	}
}

func TestCheckZillowResponseAcceptsOK(t *testing.T) {
	if err := checkZillowResponse(&azuretls.Response{
		StatusCode: 200,
		Body:       []byte("<html>property</html>"),
	}); err != nil {
		t.Fatal(err)
	}
}
