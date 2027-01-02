package app

import (
	"fmt"
	"reflect"

	"github.com/cosmos/cosmos-sdk/types/module"
	authmodule "github.com/cosmos/cosmos-sdk/x/auth"
	vestingmodule "github.com/cosmos/cosmos-sdk/x/auth/vesting"
	authzmodule "github.com/cosmos/cosmos-sdk/x/authz/module"
	bankmodule "github.com/cosmos/cosmos-sdk/x/bank"
	consensusmodule "github.com/cosmos/cosmos-sdk/x/consensus"
	distrmodule "github.com/cosmos/cosmos-sdk/x/distribution"
	evidencemodule "github.com/cosmos/cosmos-sdk/x/evidence"
	feegrantmodule "github.com/cosmos/cosmos-sdk/x/feegrant/module"
	genutilmodule "github.com/cosmos/cosmos-sdk/x/genutil"
	govmodule "github.com/cosmos/cosmos-sdk/x/gov"
	slashingmodule "github.com/cosmos/cosmos-sdk/x/slashing"
	upgrademodule "github.com/cosmos/cosmos-sdk/x/upgrade"
)

// reviewedHJCModuleTypes binds each approved module name to the concrete
// Cosmos SDK v0.55.2 implementation used by HJC. Genutil is represented by
// the SDK's GenesisOnlyAppModule wrapper; its inner AppModuleGenesis type is
// checked against this entry.
var reviewedHJCModuleTypes = map[string]reflect.Type{
	"auth":         reflect.TypeOf(authmodule.AppModule{}),
	"bank":         reflect.TypeOf(bankmodule.AppModule{}),
	"consensus":    reflect.TypeOf(consensusmodule.AppModule{}),
	"distribution": reflect.TypeOf(distrmodule.AppModule{}),
	"evidence":     reflect.TypeOf(evidencemodule.AppModule{}),
	"feegrant":     reflect.TypeOf(feegrantmodule.AppModule{}),
	"genutil":      reflect.TypeOf(genutilmodule.AppModule{}),
	"gov":          reflect.TypeOf(govmodule.AppModule{}),
	"mint":         reflect.TypeOf(HJCMintAppModule{}),
	"slashing":     reflect.TypeOf(slashingmodule.AppModule{}),
	"staking":      reflect.TypeOf(HJCStakingAppModule{}),
	"upgrade":      reflect.TypeOf(upgrademodule.AppModule{}),
	"vesting":      reflect.TypeOf(vestingmodule.AppModule{}),
	"authz":        reflect.TypeOf(authzmodule.AppModule{}),
}

// validateHJCModuleImplementation rejects a module that impersonates an
// approved SDK module by returning the same Name() value with another type.
func validateHJCModuleImplementation(name string, appModule module.AppModule) error {
	if appModule == nil {
		return fmt.Errorf("HJC SDK module %q cannot be nil", name)
	}

	expected, approved := reviewedHJCModuleTypes[name]
	if !approved {
		return fmt.Errorf("unapproved HJC SDK module %q", name)
	}

	// Cosmos SDK v0.55.2 intentionally wraps genutil's genesis-only
	// implementation in this concrete adapter. Verify both the adapter and
	// its inner implementation rather than accepting a name-only match.
	if name == "staking" {
		wrapper, ok := appModule.(HJCStakingAppModule)
		if !ok || wrapper.keeper == nil {
			return fmt.Errorf("HJC staking module must use the reviewed HJC staking wrapper and keeper")
		}
		return nil
	}
	if name == "mint" {
		wrapper, ok := appModule.(HJCMintAppModule)
		if !ok || !wrapper.initialized {
			return fmt.Errorf("HJC mint module must use the reviewed HJC mint wrapper and keeper")
		}
		return nil
	}

	if name == "genutil" {
		wrapper, ok := appModule.(module.GenesisOnlyAppModule)
		if !ok {
			return fmt.Errorf("HJC SDK module %q has unapproved implementation %T; expected module.GenesisOnlyAppModule", name, appModule)
		}
		if actual := reflect.TypeOf(wrapper.AppModuleGenesis); actual != expected {
			return fmt.Errorf("HJC SDK module %q has unapproved wrapped implementation %T; expected %s", name, wrapper.AppModuleGenesis, expected)
		}
		return nil
	}

	actual := reflect.TypeOf(appModule)
	if actual != expected {
		return fmt.Errorf(
			"HJC SDK module %q has unapproved implementation %T; expected %s",
			name, appModule, expected,
		)
	}
	return nil
}

// validateHJCModuleImplementations validates both the complete approved
// module-name set and each module's concrete SDK implementation type.
func validateHJCModuleImplementations(modules map[string]any) error {
	names := make([]string, 0, len(modules))
	for name, value := range modules {
		names = append(names, name)
		appModule, ok := value.(module.AppModule)
		if !ok {
			return fmt.Errorf("HJC SDK module %q does not implement module.AppModule (got %T)", name, value)
		}
		if err := validateHJCModuleImplementation(name, appModule); err != nil {
			return err
		}
	}
	return validateHJCModuleNames(names)
}
