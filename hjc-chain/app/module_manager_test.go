package app

import (
	"reflect"
	"strings"
	"testing"
)

func TestDefaultHJCModuleManagerOrder(t *testing.T) {
	order := DefaultHJCModuleManagerOrder()

	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{
			name: "pre blockers",
			got:  order.PreBlockers,
			want: []string{"upgrade", "auth"},
		},
		{
			name: "begin blockers",
			got:  order.BeginBlockers,
			want: []string{"mint", "distribution", "slashing", "evidence", "staking", "genutil", "authz"},
		},
		{
			name: "end blockers",
			got:  order.EndBlockers,
			want: []string{"bank", "gov", "staking", "genutil", "feegrant"},
		},
		{
			name: "genesis",
			got:  order.InitGenesis,
			want: []string{"auth", "bank", "distribution", "staking", "slashing", "gov", "mint", "genutil", "evidence", "authz", "feegrant", "upgrade", "vesting", "consensus"},
		},
		{
			name: "export",
			got:  order.ExportGenesis,
			want: []string{"consensus", "auth", "bank", "distribution", "staking", "slashing", "gov", "mint", "genutil", "evidence", "authz", "feegrant", "upgrade", "vesting"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Fatalf("unexpected module order: got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestDefaultHJCModuleManagerOrderReturnsIndependentSlices(t *testing.T) {
	first := DefaultHJCModuleManagerOrder()
	second := DefaultHJCModuleManagerOrder()
	first.InitGenesis[0] = "mutated"
	if second.InitGenesis[0] != "auth" {
		t.Fatal("module order slices must not be shared between calls")
	}
}

func TestNewHJCModuleManagerRejectsEmptyModuleSet(t *testing.T) {
	manager, err := NewHJCModuleManager()
	if err == nil {
		t.Fatal("expected an error when no SDK modules are supplied")
	}
	if manager != nil {
		t.Fatal("manager must be nil when construction fails")
	}
}

func TestValidateHJCModuleNamesAcceptsExactReviewedSet(t *testing.T) {
	names := append([]string(nil), requiredHJCModules...)
	if err := validateHJCModuleNames(names); err != nil {
		t.Fatalf("expected reviewed HJC module set to pass: %v", err)
	}
}

func TestValidateHJCModuleNamesRejectsUnreviewedModule(t *testing.T) {
	names := append([]string(nil), requiredHJCModules...)
	names = append(names, "custom-supply-module")

	err := validateHJCModuleNames(names)
	if err == nil {
		t.Fatal("expected unreviewed custom module to be rejected")
	}
	if !strings.Contains(err.Error(), "unapproved HJC SDK module") {
		t.Fatalf("unexpected error for unreviewed module: %v", err)
	}
}

func TestValidateHJCModuleNamesRejectsDuplicateModule(t *testing.T) {
	names := append([]string(nil), requiredHJCModules...)
	names = append(names, requiredHJCModules[0])

	err := validateHJCModuleNames(names)
	if err == nil {
		t.Fatal("expected duplicate module to be rejected")
	}
	if !strings.Contains(err.Error(), "duplicate HJC SDK module") {
		t.Fatalf("unexpected error for duplicate module: %v", err)
	}
}
