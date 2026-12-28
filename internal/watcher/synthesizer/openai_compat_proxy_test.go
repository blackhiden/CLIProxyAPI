package synthesizer

import (
	"testing"

	"github.com/blackhiden/CLIProxyAPI/v8/internal/config"
)

func TestSynthesizeOpenAICompatProviderProxyInheritance(t *testing.T) {
	cfg := &config.Config{
		OpenAICompatibility: []config.OpenAICompatibility{
			{
				Name:     "compat",
				BaseURL:  "https://example.invalid/v1",
				ProxyURL: "socks5://provider.example:1080",
				APIKeyEntries: []config.OpenAICompatibilityAPIKey{
					{APIKey: "fixture-a"},
					{APIKey: "fixture-b", ProxyURL: "direct"},
				},
			},
		},
	}
	auths, err := NewConfigSynthesizer().Synthesize(&SynthesisContext{
		Config:      cfg,
		IDGenerator: NewStableIDGenerator(),
	})
	if err != nil {
		t.Fatalf("Synthesize() error = %v", err)
	}
	if len(auths) != 2 {
		t.Fatalf("auths len = %d, want 2", len(auths))
	}
	got := map[string]string{}
	for _, auth := range auths {
		got[auth.Attributes["api_key"]] = auth.ProxyURL
	}
	if got["fixture-a"] != "socks5://provider.example:1080" {
		t.Fatalf("inherited auth proxy = %q", got["fixture-a"])
	}
	if got["fixture-b"] != "direct" {
		t.Fatalf("override auth proxy = %q, want direct", got["fixture-b"])
	}
}

func TestSynthesizeOpenAICompatKeylessProviderProxy(t *testing.T) {
	cfg := &config.Config{
		OpenAICompatibility: []config.OpenAICompatibility{
			{
				Name:     "keyless",
				BaseURL:  "https://example.invalid/v1",
				ProxyURL: "direct",
			},
		},
	}
	auths, err := NewConfigSynthesizer().Synthesize(&SynthesisContext{
		Config:      cfg,
		IDGenerator: NewStableIDGenerator(),
	})
	if err != nil {
		t.Fatalf("Synthesize() error = %v", err)
	}
	if len(auths) != 1 || auths[0].ProxyURL != "direct" {
		t.Fatalf("keyless provider auths = %#v, want one direct proxy", auths)
	}
}
