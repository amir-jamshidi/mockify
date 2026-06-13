package template

import "testing"

func TestResolveStringPreservesUnknownPlaceholder(t *testing.T) {
	got := Resolve(map[string]interface{}{
		"message": "hello {{param.name}}",
	}, &Context{
		Params: map[string]string{},
	})

	result, ok := got.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", got)
	}

	if result["message"] != "hello {{param.name}}" {
		t.Fatalf("unexpected resolved value: %v", result["message"])
	}
}

func TestResolveFakeValue(t *testing.T) {
	got := Resolve("{{fake.uuid}}", &Context{})
	value, ok := got.(string)
	if !ok {
		t.Fatalf("expected string result, got %T", got)
	}

	if value == "{{fake.uuid}}" {
		t.Fatal("expected fake uuid placeholder to resolve")
	}
}
