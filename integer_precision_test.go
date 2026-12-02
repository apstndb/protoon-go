package protoon

import (
	"strings"
	"testing"

	"github.com/apstndb/protoon-go/testdata"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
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

func TestBracketedAliasAndExtensionPrecedence(t *testing.T) {
	doubleType := descriptorpb.FieldDescriptorProto_TYPE_DOUBLE
	integerType := descriptorpb.FieldDescriptorProto_TYPE_INT64
	const signedName = "[protoon.precisiontest.precise_extension]"
	const doubleName = "[protoon.precisiontest.double_extension]"
	file, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:    proto.String("local_precedence_probe.proto"),
		Package: proto.String("protoon.precisiontest"),
		Syntax:  proto.String("proto2"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: proto.String("Container"),
			ExtensionRange: []*descriptorpb.DescriptorProto_ExtensionRange{{
				Start: proto.Int32(100), End: proto.Int32(102),
			}},
			Field: []*descriptorpb.FieldDescriptorProto{
				{Name: proto.String("double_alias"), Number: proto.Int32(1), Type: &doubleType, JsonName: proto.String(signedName)},
				{Name: proto.String("integer_alias"), Number: proto.Int32(2), Type: &integerType, JsonName: proto.String(doubleName)},
			},
		}},
		Extension: []*descriptorpb.FieldDescriptorProto{
			{Name: proto.String("precise_extension"), Number: proto.Int32(100), Type: &integerType, Extendee: proto.String(".protoon.precisiontest.Container")},
			{Name: proto.String("double_extension"), Number: proto.Int32(101), Type: &doubleType, Extendee: proto.String(".protoon.precisiontest.Container")},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var registered []protoreflect.ExtensionType
	for i := 0; i < file.Extensions().Len(); i++ {
		field := file.Extensions().Get(i)
		// Go may execute a test more than once in the same process with -count.
		extension, err := protoregistry.GlobalTypes.FindExtensionByName(field.FullName())
		if err == protoregistry.NotFound {
			extension = dynamicpb.NewExtensionType(field)
			if err := protoregistry.GlobalTypes.RegisterExtension(extension); err != nil {
				t.Fatal(err)
			}
		} else if err != nil {
			t.Fatal(err)
		}
		registered = append(registered, extension)
	}
	desc := registered[0].TypeDescriptor().ContainingMessage()
	decode := UnmarshalOptions{}
	out := dynamicpb.NewMessage(desc)
	err = decode.Unmarshal([]byte(`"`+signedName+`": 9007199254740993`), out)
	if err == nil || !strings.Contains(err.Error(), "use a quoted decimal string") {
		t.Errorf("bare integer ext accepted: %v, %v", out, err)
	}
	out = dynamicpb.NewMessage(desc)
	err = decode.Unmarshal([]byte(`"`+doubleName+`": 9007199254740992`), out)
	if err != nil || !proto.HasExtension(out, registered[1]) {
		t.Errorf("safe float ext rejected: %v, %v", out, err)
	}
}
