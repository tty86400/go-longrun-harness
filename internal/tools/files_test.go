package tools

import "testing"

func TestSafeJoin(t *testing.T) {
	_, err := safeJoin("/tmp/root", "../escape")
	if err == nil {
		t.Fatal("expected error for escaping path")
	}
}
