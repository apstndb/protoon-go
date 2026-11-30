package protoon

import (
	"strings"
	"testing"

	"github.com/apstndb/protoon-go/testdata"
	"github.com/toon-format/toon-go"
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

func TestMarshalUsesPlainArrayLengths(t *testing.T) {
	msg := &testdata.Person{Tags: []string{"go", "proto"}}
	opts := MarshalOptions{EncoderOptions: []toon.EncoderOption{
		toon.WithLengthMarkers(true),
		toon.WithArrayDelimiter(toon.DelimiterPipe),
	}}
	const want = "tags[2|]: go|proto"
	for _, tc := range []struct {
		name string
		run  func() ([]byte, error)
	}{
		{"Marshal", func() ([]byte, error) { return opts.Marshal(msg) }},
		{"MarshalAny", func() ([]byte, error) { return opts.MarshalAny(msg) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.run()
			if err != nil || string(got) != want {
				t.Fatalf("got %q, %v, want %q", got, err, want)
			}
		})
	}
}

func TestUnmarshalRejectsLegacyArrayLengthMarkers(t *testing.T) {
	for _, doc := range []string{
		"[#2]: go,proto",
		"tags[#2|]: go|proto",
		"\"a:b\"[#2]: go,proto",
		"outer[1]:\n  - [#2]: go,proto",
		"outer:\r\n  inner[#1]{\"a:b\"}:\r\n    value",
	} {
		var value structpb.Value
		err := (UnmarshalOptions{}).Unmarshal([]byte(doc), &value)
		if err == nil || !strings.Contains(err.Error(), "legacy array length marker") {
			t.Errorf("Unmarshal(%q) = %v, want a legacy array length marker error", doc, err)
		}
	}
}

func TestUnmarshalPreservesArrayMarkerText(t *testing.T) {
	for _, doc := range []string{
		"\"[#2]: go,proto\"",
		"key: \"[#2]: go,proto\"",
		"\"key[#2]: literal\"[2]: go,proto",
		"key[1]{item}:\n  \"[#2]: go,proto\"",
		"scalar[#2]",
	} {
		var value structpb.Value
		if err := (UnmarshalOptions{}).Unmarshal([]byte(doc), &value); err != nil {
			t.Errorf("Unmarshal(%q) failed: %v", doc, err)
		}
	}
}
