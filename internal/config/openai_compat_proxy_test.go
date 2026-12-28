package config

import "testing"

func TestV8OpenAICompatibilityProviderProxy(t *testing.T) {
	raw := []byte(`config-version: 8
api-keys:
  openai-compatibility:
    - name: compat
      base-url: https://example.invalid/v1
      proxy-url: " socks5://provider.example:1080 "
      keys:
        - api-key: fixture-a
        - api-key: fixture-b
          proxy-url: direct
`)
	if err := ValidateV8Config(raw); err != nil {
		t.Fatalf("ValidateV8Config() error = %v", err)
	}
	cfg, err := ParseConfigBytes(raw)
	if err != nil {
		t.Fatalf("ParseConfigBytes() error = %v", err)
	}
	if len(cfg.OpenAICompatibility) != 1 {
		t.Fatalf("OpenAICompatibility len = %d, want 1", len(cfg.OpenAICompatibility))
	}
	compat := cfg.OpenAICompatibility[0]
	if compat.ProxyURL != "socks5://provider.example:1080" {
		t.Fatalf("provider proxy = %q", compat.ProxyURL)
	}
	if len(compat.APIKeyEntries) != 2 {
		t.Fatalf("APIKeyEntries len = %d, want 2", len(compat.APIKeyEntries))
	}
	if got := compat.EffectiveProxyURL(&compat.APIKeyEntries[0]); got != "socks5://provider.example:1080" {
		t.Fatalf("inherited key proxy = %q", got)
	}
	if got := compat.EffectiveProxyURL(&compat.APIKeyEntries[1]); got != "direct" {
		t.Fatalf("key override proxy = %q, want direct", got)
	}
}
