package executor

import (
	"errors"
	"testing"

	"github.com/blackhiden/CLIProxyAPI/v8/internal/codexvideo"
	"github.com/blackhiden/CLIProxyAPI/v8/internal/config"
	"github.com/blackhiden/CLIProxyAPI/v8/sdk/cliproxy/auth"
	core "github.com/blackhiden/CLIProxyAPI/v8/sdk/cliproxy/executor"
	"github.com/blackhiden/CLIProxyAPI/v8/sdk/translator"
)

func TestVideoRejectsNonSubscriptionBeforeUpload(t *testing.T) {
	ctx := codexvideo.WithFile(t.Context(), "file-control", []byte("media"))
	e := NewCodexExecutor(&config.Config{})
	for _, a := range []*auth.Auth{nil, {}, {Attributes: map[string]string{"api_key": "fake"}}, {Attributes: map[string]string{"base_url": "https://example.invalid"}, Metadata: map[string]any{"access_token": "fixture", "account_id": "example"}}} {
		_, err := e.Execute(ctx, a, core.Request{}, core.Options{SourceFormat: translator.FormatOpenAIResponse})
		if !errors.Is(err, codexvideo.ErrUnsupported) {
			t.Fatalf("expected rejection, got %v", err)
		}
	}
}
