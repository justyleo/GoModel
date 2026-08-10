package config

import "testing"

func TestResolveConfiguredProviderModelsModeDefaultsToMerge(t *testing.T) {
	if got := ResolveConfiguredProviderModelsMode(""); got != ConfiguredProviderModelsModeMerge {
		t.Fatalf("ResolveConfiguredProviderModelsMode(\"\") = %q, want %q", got, ConfiguredProviderModelsModeMerge)
	}
}
