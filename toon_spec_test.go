package protoon

import (
	"testing"

	"github.com/apstndb/protoon-go/testdata"
	"github.com/toon-format/toon-go"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
)

func TestDottedKeysAreLiteral(t *testing.T) {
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
		t.Fatalf("Unmarshal: %v", err)
	}
	if !proto.Equal(&got, want) {
		t.Errorf("Unmarshal() = %v, want %v", &got, want)
	}

	encoded, err := Marshal(want)
	if err != nil || string(encoded) != doc {
		t.Errorf("Marshal() = %q, %v, want %q", encoded, err, doc)
	}
}

func TestTOONArrayHeader(t *testing.T) {
	msg := &testdata.Person{Tags: []string{"go", "proto"}}
	opts := MarshalOptions{EncoderOptions: []toon.EncoderOption{
		toon.WithDelimiter(toon.DelimiterPipe),
	}}
	const doc = "tags[2|]: go|proto"
	if b, err := opts.Marshal(msg); err != nil || string(b) != doc {
		t.Errorf("Marshal() = %q, %v, want %q", b, err, doc)
	}
	if b, err := opts.MarshalAny(msg); err != nil || string(b) != doc {
		t.Errorf("MarshalAny() = %q, %v, want %q", b, err, doc)
	}

	var decoded testdata.Person
	if err := (UnmarshalOptions{}).Unmarshal([]byte(doc), &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !proto.Equal(msg, &decoded) {
		t.Errorf("Unmarshal() = %v, want %v", &decoded, msg)
	}
}

func TestUnmarshalLegacyArrayLengthMarker(t *testing.T) {
	opts := UnmarshalOptions{}
	for _, doc := range []string{
		"[#2]: go,proto",
		"tags[#2|]: go|proto",
		"\"a:b\"[#2]: go,proto",
		"outer[1]:\n  - [#2]: go,proto",
		"outer:\r\n  inner[#1]{\"a:b\"}:\r\n    value",
	} {
		var value structpb.Value
		if err := opts.Unmarshal([]byte(doc), &value); err == nil {
			t.Errorf("Unmarshal(%q) succeeded, want an invalid header error", doc)
		}
	}
	const literal = "[#2]: go,proto"
	var value structpb.Value
	if err := opts.Unmarshal([]byte(`"`+literal+`"`), &value); err != nil || value.GetStringValue() != literal {
		t.Errorf("Unmarshal(quoted marker) = %v, %v, want %q", &value, err, literal)
	}
}

func TestTOONTabularForms(t *testing.T) {
	for _, tc := range []struct {
		name string
		data any
		doc  string
	}{
		{
			name: "nested columns",
			data: []any{
				map[string]any{"id": 1, "site": map[string]any{"city": "Tokyo"}},
				map[string]any{"id": 2, "site": map[string]any{"city": "Osaka"}},
			},
			doc: "[2]{id,site{city}}:\n  1,Tokyo\n  2,Osaka",
		},
		{
			name: "keyed table",
			data: map[string]any{"people": map[string]any{
				"ada": map[string]any{"age": 30},
				"bob": map[string]any{"age": 25},
			}},
			doc: "people[2:]{age}:\n  ada: 30\n  bob: 25",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := structpb.NewValue(tc.data)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := MarshalAny(tc.data)
			if err != nil || string(encoded) != tc.doc {
				t.Fatalf("MarshalAny() = %q, %v, want %q", encoded, err, tc.doc)
			}
			var got structpb.Value
			if err := (UnmarshalOptions{}).Unmarshal(encoded, &got); err != nil || !proto.Equal(&got, want) {
				t.Errorf("Unmarshal() = %v, %v, want %v", &got, err, want)
			}
		})
	}
}
