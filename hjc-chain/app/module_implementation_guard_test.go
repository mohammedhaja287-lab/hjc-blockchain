package app

import (
	"strings"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/module"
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
