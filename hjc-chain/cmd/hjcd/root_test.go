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
