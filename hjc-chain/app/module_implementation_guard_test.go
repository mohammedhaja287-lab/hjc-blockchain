package app

import (
	"strings"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/module"
	genutilmodule "github.com/cosmos/cosmos-sdk/x/genutil"
)

// impersonatingHJCModule deliberately claims an approved SDK module name
// without using the corresponding Cosmos SDK implementation.
type impersonatingHJCModule struct {
	module.AppModule
}

func (impersonatingHJCModule) Name() string { return "auth" }

func TestValidateHJCModuleImplementationRejectsNameImpersonation(t *testing.T) {
	err := validateHJCModuleImplementation("auth", impersonatingHJCModule{})
	if err == nil {
		t.Fatal("expected a module with an impersonated approved name to be rejected")
	}
	if !strings.Contains(err.Error(), "unapproved implementation") {
		t.Fatalf("unexpected error for impersonated module: %v", err)
	}
}

func TestValidateHJCModuleImplementationRejectsUnknownName(t *testing.T) {
	err := validateHJCModuleImplementation("custom-supply-module", impersonatingHJCModule{})
	if err == nil {
		t.Fatal("expected an unapproved module name to be rejected")
	}
	if !strings.Contains(err.Error(), "unapproved HJC SDK module") {
		t.Fatalf("unexpected error for unapproved module: %v", err)
	}
}

func TestValidateHJCModuleImplementationAcceptsReviewedGenutilWrapper(t *testing.T) {
	genutil := module.NewGenesisOnlyAppModule(genutilmodule.AppModule{})
	if err := validateHJCModuleImplementation("genutil", genutil); err != nil {
		t.Fatalf("expected the reviewed SDK genutil wrapper to pass: %v", err)
	}
}
