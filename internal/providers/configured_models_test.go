package providers

import (
	"errors"
	"testing"

	"github.com/enterpilot/gomodel/config"
	"github.com/enterpilot/gomodel/internal/core"
)

func TestApplyConfiguredProviderModels_BackfillsZeroCreatedForUpstreamMatch(t *testing.T) {
	resp, reason := applyConfiguredProviderModels(
		"test",
		"test-type",
		config.ConfiguredProviderModelsModeAllowlist,
		[]string{"configured-model"},
		&core.ModelsResponse{
			Object: "list",
			Data: []core.Model{
				{ID: "configured-model", Object: "model", OwnedBy: "upstream"},
			},
		},
		nil,
		123,
	)

	if reason != configuredProviderModelsAllowlist {
		t.Fatalf("reason = %q, want %q", reason, configuredProviderModelsAllowlist)
	}
	if resp == nil || len(resp.Data) != 1 {
		t.Fatalf("resp = %+v, want one configured model", resp)
	}
	if resp.Data[0].Created != 123 {
		t.Fatalf("Created = %d, want fallback timestamp 123", resp.Data[0].Created)
	}
	if resp.Data[0].OwnedBy != "upstream" {
		t.Fatalf("OwnedBy = %q, want upstream metadata preserved", resp.Data[0].OwnedBy)
	}
}

func TestApplyConfiguredProviderModels_MergePreservesUpstreamOrderAndAppendsConfiguredModels(t *testing.T) {
	resp, reason := applyConfiguredProviderModels(
		"test",
		"test-type",
		config.ConfiguredProviderModelsModeMerge,
		[]string{"shared", "configured-only"},
		&core.ModelsResponse{
			Object: "list",
			Data: []core.Model{
				{ID: "upstream-only", Object: "model", OwnedBy: "upstream", Created: 10},
				{ID: "shared", Object: "model", OwnedBy: "upstream"},
			},
		},
		nil,
		123,
	)

	if reason != configuredProviderModelsMerge {
		t.Fatalf("reason = %q, want %q", reason, configuredProviderModelsMerge)
	}
	if resp == nil || len(resp.Data) != 3 {
		t.Fatalf("resp = %+v, want three merged models", resp)
	}
	wantIDs := []string{"upstream-only", "shared", "configured-only"}
	for i, wantID := range wantIDs {
		if resp.Data[i].ID != wantID {
			t.Fatalf("resp.Data[%d].ID = %q, want %q", i, resp.Data[i].ID, wantID)
		}
	}
	if resp.Data[1].OwnedBy != "upstream" || resp.Data[1].Created != 123 {
		t.Fatalf("shared model = %+v, want upstream metadata with fallback timestamp", resp.Data[1])
	}
	if resp.Data[2].OwnedBy != "test-type" || resp.Data[2].Created != 123 {
		t.Fatalf("configured-only model = %+v, want synthesized metadata", resp.Data[2])
	}
}

func TestApplyConfiguredProviderModels_MergeUsesConfiguredModelsWhenUpstreamFails(t *testing.T) {
	resp, reason := applyConfiguredProviderModels(
		"test",
		"test-type",
		config.ConfiguredProviderModelsModeMerge,
		[]string{"configured-only"},
		nil,
		errors.New("models unavailable"),
		123,
	)

	if reason != configuredProviderModelsUpstreamError {
		t.Fatalf("reason = %q, want %q", reason, configuredProviderModelsUpstreamError)
	}
	if resp == nil || len(resp.Data) != 1 || resp.Data[0].ID != "configured-only" {
		t.Fatalf("resp = %+v, want configured fallback model", resp)
	}
}

func TestApplyConfiguredProviderModels_MergeTreatsEmptyUpstreamAsSuccessfulUnion(t *testing.T) {
	resp, reason := applyConfiguredProviderModels(
		"test",
		"test-type",
		config.ConfiguredProviderModelsModeMerge,
		[]string{"configured-only"},
		&core.ModelsResponse{Object: "list"},
		nil,
		123,
	)

	if reason != configuredProviderModelsMerge {
		t.Fatalf("reason = %q, want %q", reason, configuredProviderModelsMerge)
	}
	if resp == nil || len(resp.Data) != 1 || resp.Data[0].ID != "configured-only" {
		t.Fatalf("resp = %+v, want configured model unioned with empty upstream", resp)
	}
}
