package app

import (
	"reflect"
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
