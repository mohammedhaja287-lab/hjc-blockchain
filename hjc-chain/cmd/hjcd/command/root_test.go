package hjcd

import "testing"

func TestRootCommandRegistersInitAndStart(t *testing.T) {
	root := NewRootCmd()
	if root == nil {
		t.Fatal("NewRootCmd returned nil")
	}

	required := map[string]bool{
		"init":   false,
		"start":  false,
		"export": false,
		"status": false,
	}
	for _, command := range root.Commands() {
		if _, ok := required[command.Name()]; ok {
			required[command.Name()] = true
		}
	}
	for name, found := range required {
		if !found {
			t.Errorf("HJC daemon command %q was not registered", name)
		}
	}
}

func TestInitCommandDefaultsToHJCDenom(t *testing.T) {
	root := NewRootCmd()
	initCmd, _, err := root.Find([]string{"init"})
	if err != nil {
		t.Fatalf("find init command: %v", err)
	}
	flag := initCmd.Flags().Lookup("default-denom")
	if flag == nil {
		t.Fatal("init command is missing --default-denom")
	}
	if flag.DefValue != "uhjc" || flag.Value.String() != "uhjc" {
		t.Fatalf("init default denomination = %q (value %q), want uhjc", flag.DefValue, flag.Value.String())
	}
}
