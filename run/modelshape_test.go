package run

import "testing"

// OpenRouter's "latest" aliases start with "~": a turn may name one, and a
// name still never starts with a dash.
func TestModelMayBeAnOpenRouterLatestAlias(t *testing.T) {
	for _, m := range []string{"~anthropic/claude-sonnet-latest", "~openai/gpt-mini-latest"} {
		if why := CheckPrompt("hi", m); why != "" {
			t.Errorf("CheckPrompt(%q) = %q, want it accepted", m, why)
		}
	}
	for _, m := range []string{"~", "~-x", "~~a", "-~a", "a~b", "~/x"} {
		if CheckPrompt("hi", m) == "" {
			t.Errorf("CheckPrompt(%q) accepted it, want it refused", m)
		}
	}
}
