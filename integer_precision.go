package protoon

import (
	"fmt"
	"math"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// TOON's decoder converts bare numbers to float64 before we see them.
// Validate only protobuf integer destinations, leaving floating-point
// fields and string values to the ordinary ProtoJSON decoder.
func checkTOONIntegerPrecision(value any, desc protoreflect.MessageDescriptor) error {
	switch desc.FullName() {
	case "google.protobuf.Int64Value", "google.protobuf.UInt64Value":
		return checkBareInteger(value)
	case "google.protobuf.Any":
		obj, _ := value.(map[string]any)
		url, _ := obj["@type"].(string)
		typ, err := protoregistry.GlobalTypes.FindMessageByURL(url)
		if err != nil {
			return nil // ProtoJSON reports malformed or unknown types.
		}
		payload := typ.Descriptor()
		switch payload.FullName() {
		case "google.protobuf.Int64Value", "google.protobuf.UInt64Value", "google.protobuf.Any":
			return checkTOONIntegerPrecision(obj["value"], payload)
		default:
			return checkTOONMessageFields(obj, payload)
		}
	default:
		obj, _ := value.(map[string]any)
		return checkTOONMessageFields(obj, desc)
	}
}

func checkTOONMessageFields(obj map[string]any, desc protoreflect.MessageDescriptor) error {
	for name, value := range obj {
		var field protoreflect.FieldDescriptor
		if strings.HasPrefix(name, "[") && strings.HasSuffix(name, "]") {
			// ProtoJSON reserves bracketed names for extensions, even if
			// an ordinary field happens to declare the same JSON name.
			ext, err := protoregistry.GlobalTypes.FindExtensionByName(protoreflect.FullName(name[1 : len(name)-1]))
			if err == nil {
				candidate := ext.TypeDescriptor()
				if desc.ExtensionRanges().Has(candidate.Number()) && candidate.ContainingMessage().FullName() == desc.FullName() {
					field = candidate
				}
			}
		} else {
			field = desc.Fields().ByJSONName(name)
			if field == nil {
				field = desc.Fields().ByTextName(name)
			}
		}
		if field != nil {
			if err := checkTOONFieldPrecision(value, field); err != nil {
				return fmt.Errorf("field %s: %w", name, err)
			}
		}
	}
	return nil
}

func checkTOONFieldPrecision(value any, field protoreflect.FieldDescriptor) error {
	switch {
	case field.IsList():
		list, _ := value.([]any)
		for _, item := range list {
			if err := checkTOONSingularPrecision(item, field); err != nil {
				return err
			}
		}
	case field.IsMap():
		obj, _ := value.(map[string]any)
		for _, item := range obj {
			if err := checkTOONSingularPrecision(item, field.MapValue()); err != nil {
				return err
			}
		}
	default:
		return checkTOONSingularPrecision(value, field)
	}
	return nil
}

func checkTOONSingularPrecision(value any, field protoreflect.FieldDescriptor) error {
	switch field.Kind() {
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind,
		protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return checkBareInteger(value)
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return checkTOONIntegerPrecision(value, field.Message())
	}
	return nil
}

func checkBareInteger(value any) error {
	if n, ok := value.(float64); ok && math.Abs(n) >= 1<<53 {
		return fmt.Errorf("bare integer exceeds the safe TOON range; use a quoted decimal string")
	}
	return nil
}
