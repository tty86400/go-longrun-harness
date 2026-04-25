package harness

import "testing"

func TestExtractJSONObject(t *testing.T) {
	got, err := extractJSONObject("```json\n{\"a\":1,\"b\":{\"c\":2}}\n```")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "{\"a\":1,\"b\":{\"c\":2}}"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
