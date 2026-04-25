package provider

import "testing"

func TestGetPath(t *testing.T) {
	value := map[string]any{
		"choices": []any{
			map[string]any{
				"message": map[string]any{
					"content": "hello",
				},
			},
		},
	}
	got, err := getPath(value, "choices.0.message.content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.(string) != "hello" {
		t.Fatalf("got %v want hello", got)
	}
}
