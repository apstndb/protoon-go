package protoon

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/apstndb/protoon-go/testdata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestRoundTripUnknownEnumNumbers(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts MarshalOptions
	}{
		{"emit enum names", MarshalOptions{EmitEnumNames: true}},
		{"protojson compatible", MarshalOptions{ProtoJSONCompat: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, status := range []testdata.Status{123, -7} {
				original := &testdata.Person{Status: status}
				data, err := tc.opts.Marshal(original)
				if err != nil {
					t.Fatalf("Marshal with status %d: %v", status, err)
				}
				var decoded testdata.Person
				if err := (UnmarshalOptions{ProtoJSONCompat: tc.opts.ProtoJSONCompat}).Unmarshal(data, &decoded); err != nil {
					t.Fatalf("Unmarshal status %d from %q: %v", status, data, err)
				}
				if !proto.Equal(original, &decoded) {
					t.Errorf("status after round trip through %q = %d, want %d", data, decoded.Status, status)
				}
			}
		})
	}
}

func TestRoundTripInt64Precision(t *testing.T) {
	original := &testdata.AllTypes{
		Int64Field:  math.MaxInt64,
		Uint64Field: math.MaxUint64,
	}

	for _, tc := range []struct {
		name   string
		compat bool
	}{
		{name: "default"},
		{name: "protojson compatible", compat: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, err := (MarshalOptions{ProtoJSONCompat: tc.compat}).Marshal(original)
			if err != nil {
				t.Fatalf("Marshal failed: %v", err)
			}
			for _, want := range []string{`"9223372036854775807"`, `"18446744073709551615"`} {
				if !strings.Contains(string(b), want) {
					t.Errorf("Marshal() = %q, want quoted integer %s", b, want)
				}
			}

			var decoded testdata.AllTypes
			if err := (UnmarshalOptions{ProtoJSONCompat: tc.compat}).Unmarshal(b, &decoded); err != nil {
				t.Fatalf("Unmarshal failed: %v", err)
			}
			if !proto.Equal(original, &decoded) {
				t.Errorf("round-trip mismatch:\noriginal: %s\ndecoded:  %s",
					protojson.Format(original), protojson.Format(&decoded))
			}
		})
	}
}

func TestRoundTripWKT(t *testing.T) {
	original := &testdata.Company{
		Name:      "Acme",
		FoundedAt: timestamppb.New(time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC)),
		Uptime:    durationpb.New(24 * time.Hour),
	}

	b, err := MarshalOptions{ProtoJSONCompat: true}.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	t.Logf("TOON:\n%s", string(b))

	var decoded testdata.Company
	if err := (UnmarshalOptions{ProtoJSONCompat: true}).Unmarshal(b, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !proto.Equal(original, (&decoded)) {
		t.Errorf("round-trip mismatch:\noriginal: %s\ndecoded:  %s",
			protojson.Format(original), protojson.Format(&decoded))
	}
}

func TestRoundTripFieldMask(t *testing.T) {
	original := &testdata.WKTTest{
		Mask: &fieldmaskpb.FieldMask{Paths: []string{"user_name", "profile_picture"}},
	}

	b, err := MarshalOptions{ProtoJSONCompat: true}.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}
	t.Logf("TOON:\n%s", string(b))

	var decoded testdata.WKTTest
	if err := (UnmarshalOptions{ProtoJSONCompat: true}).Unmarshal(b, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if !proto.Equal(original, (&decoded)) {
		t.Errorf("round-trip mismatch:\noriginal: %s\ndecoded:  %s",
			protojson.Format(original), protojson.Format(&decoded))
	}
}

func TestRoundTripEmptyMessage(t *testing.T) {
	for _, mode := range []struct {
		name   string
		compat bool
	}{
		{name: "default"},
		{name: "protojson compatible", compat: true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				name string
				msg  proto.Message
				want string
			}{
				{"empty well-known type", &emptypb.Empty{}, ""},
				{"ordinary message", &testdata.Person{}, ""},
				{"empty Struct", &structpb.Struct{}, ""},
				{"empty object in Value", structpb.NewStructValue(&structpb.Struct{}), ""},
				{"braces in StringValue", wrapperspb.String("{}"), `"{}"`},
				{"braces in Value", structpb.NewStringValue("{}"), `"{}"`},
			} {
				t.Run(tc.name, func(t *testing.T) {
					opts := MarshalOptions{ProtoJSONCompat: mode.compat}
					encoded, err := opts.Marshal(tc.msg)
					if err != nil {
						t.Fatal(err)
					}
					if string(encoded) != tc.want {
						t.Errorf("Marshal() = %q, want %q", encoded, tc.want)
					}
					encodedAny, err := opts.MarshalAny(tc.msg)
					if err != nil || string(encodedAny) != tc.want {
						t.Errorf("MarshalAny() = %q, %v, want %q", encodedAny, err, tc.want)
					}
					dst := tc.msg.ProtoReflect().New().Interface()
					if err := (UnmarshalOptions{ProtoJSONCompat: mode.compat}).Unmarshal(encoded, dst); err != nil {
						t.Fatalf("Unmarshal(%q): %v", encoded, err)
					}
					if !proto.Equal(tc.msg, dst) {
						t.Errorf("round trip via %q: got %v, want %v", encoded, dst, tc.msg)
					}
				})
			}
		})
	}
}

func TestUnmarshalEmptyObjectClearsDestination(t *testing.T) {
	for _, input := range [][]byte{nil, []byte(" \n"), []byte("# comment\n\n  # indented comment\n"), []byte("{}"), []byte(" \n{}\n")} {
		dst := &testdata.Person{Name: "previous"}
		if err := (UnmarshalOptions{}).Unmarshal(input, dst); err != nil {
			t.Fatalf("Unmarshal(%q): %v", input, err)
		}
		if dst.Name != "" {
			t.Errorf("Unmarshal(%q) left Name = %q", input, dst.Name)
		}
	}
}

func TestUnmarshalEmptyInputWithoutDestination(t *testing.T) {
	for _, dst := range []proto.Message{nil, (*emptypb.Empty)(nil)} {
		if err := (UnmarshalOptions{}).Unmarshal(nil, dst); err != nil {
			t.Errorf("Unmarshal(nil, %T): %v", dst, err)
		}
	}
}
