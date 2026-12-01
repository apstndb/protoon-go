package protoon

import (
	"strings"
	"testing"

	"github.com/apstndb/protoon-go/testdata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TestUnmarshalRejectsBareUnsafeIntegers(t *testing.T) {
	for _, tc := range []struct {
		doc  string
		dest proto.Message
	}{
		{"int64_field: 9007199254740993", &testdata.AllTypes{}},
		{"int64Field: -9007199254740993", &testdata.AllTypes{}},
		{"uint64Field: 9007199254740992", &testdata.AllTypes{}},
		{"9007199254740993", &wrapperspb.Int64Value{}},
		{"9007199254740993", &wrapperspb.UInt64Value{}},
		{"\"@type\": \"type.googleapis.com/google.protobuf.Int64Value\"\nvalue: 9007199254740993", &anypb.Any{}},
		{"\"@type\": \"type.googleapis.com/testdata.AllTypes\"\nint64Field: 9007199254740993", &anypb.Any{}},
	} {
		for _, compat := range []bool{false, true} {
			err := (UnmarshalOptions{ProtoJSONCompat: compat}).Unmarshal([]byte(tc.doc), tc.dest)
			if err == nil || !strings.Contains(err.Error(), "use a quoted decimal string") {
				t.Errorf("Unmarshal(%q, compat=%t) = %v, want safe range error", tc.doc, compat, err)
			}
		}
	}
}

func TestUnmarshalAcceptsSafeNumbersAndQuotedInt64(t *testing.T) {
	const doc = "int64_field: \"9007199254740993\"\nuint64_field: 9007199254740991\ndouble_field: 9007199254740992"
	var got testdata.AllTypes
	err := (UnmarshalOptions{}).Unmarshal([]byte(doc), &got)
	if err != nil || got.Int64Field != 9007199254740993 || got.Uint64Field != 9007199254740991 || got.DoubleField != 9007199254740992 {
		t.Fatalf("Unmarshal() = %v, %v", &got, err)
	}
}

func TestUnsafeIntegersInCollections(t *testing.T) {
	repeated := descriptorpb.FieldDescriptorProto_LABEL_REPEATED
	int64Type := descriptorpb.FieldDescriptorProto_TYPE_INT64
	stringType := descriptorpb.FieldDescriptorProto_TYPE_STRING
	messageType := descriptorpb.FieldDescriptorProto_TYPE_MESSAGE
	entry := &descriptorpb.DescriptorProto{
		Name:    proto.String("ByNameEntry"),
		Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)},
		Field: []*descriptorpb.FieldDescriptorProto{
			{Name: proto.String("key"), Number: proto.Int32(1), Type: &stringType},
			{Name: proto.String("value"), Number: proto.Int32(2), Type: &int64Type},
		},
	}
	file, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name: proto.String("values.proto"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name:       proto.String("Values"),
			NestedType: []*descriptorpb.DescriptorProto{entry},
			Field: []*descriptorpb.FieldDescriptorProto{
				{Name: proto.String("items"), Number: proto.Int32(1), Label: &repeated, Type: &int64Type},
				{Name: proto.String("by_name"), Number: proto.Int32(2), Label: &repeated, Type: &messageType, TypeName: proto.String(".Values.ByNameEntry")},
			},
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []string{"items[1]: 9007199254740993", "byName:\n  first: 9007199254740993"} {
		msg := dynamicpb.NewMessage(file.Messages().Get(0))
		err := (UnmarshalOptions{}).Unmarshal([]byte(doc), msg)
		if err == nil || !strings.Contains(err.Error(), "use a quoted decimal string") {
			t.Errorf("Unmarshal(%q) = %v, want safe range error", doc, err)
		}
	}
}
