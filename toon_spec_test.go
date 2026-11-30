package protoon

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestDottedKeysAreLiteralByDefault(t *testing.T) {
	// TOON 1.5 defaults both key folding and path expansion to off.
	const doc = "user:\n  name: Grace\nuser.name: Ada"
	want, err := structpb.NewStruct(map[string]any{
		"user":      map[string]any{"name": "Grace"},
		"user.name": "Ada",
	})
	if err != nil {
		t.Fatal(err)
	}

	var got structpb.Struct
	if err := (UnmarshalOptions{}).Unmarshal([]byte(doc), &got); err != nil {
		t.Fatalf("Unmarshal() failed: %v", err)
	}
	if !proto.Equal(&got, want) {
		t.Errorf("Unmarshal() = %v, want %v", &got, want)
	}

	encoded, err := Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() failed: %v", err)
	}
	if string(encoded) != doc {
		t.Errorf("Marshal() = %q, want %q", encoded, doc)
	}
}
