package protoon

import (
	"encoding/json"
	"fmt"

	"github.com/toon-format/toon-go"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// UnmarshalOptions configures how a TOON document is converted to proto.Message.
type UnmarshalOptions struct {
	// ProtoJSONCompat is retained for API compatibility. Both modes accept
	// the field names and numeric strings supported by ProtoJSON.
	ProtoJSONCompat bool
}

// Unmarshal parses a TOON document and populates the given proto.Message.
// Supply 64-bit integers outside the IEEE 754 safe integer range as quoted
// decimal strings. Bare values in this range return an error.
func (o UnmarshalOptions) Unmarshal(data []byte, m proto.Message) error {
	if len(data) == 0 {
		return nil
	}

	// Decode TOON into a Go value.
	var v any
	if err := toon.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("protoon: toon unmarshal: %w", err)
	}

	if m != nil {
		if err := checkTOONIntegerPrecision(v, m.ProtoReflect().Descriptor()); err != nil {
			return fmt.Errorf("protoon: %w", err)
		}
	}

	// Marshal the Go value to JSON.
	jb, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("protoon: json marshal: %w", err)
	}

	// Unmarshal JSON into the proto message using protojson.
	if err := protojson.Unmarshal(jb, m); err != nil {
		return fmt.Errorf("protoon: protojson unmarshal: %w", err)
	}

	return nil
}
