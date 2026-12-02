# protoon-go

**ProtoJSON for [TOON v4.4](https://github.com/toon-format/spec/blob/v4.4.0/SPEC.md)** — a Go package that converts protocol buffer messages to the TOON format.

> **proto + toon = protoon**

This package is modeled after [ProtoJSON](https://protobuf.dev/programming-guides/json/), the canonical JSON mapping for Protocol Buffers. Just as ProtoJSON defines how `proto.Message` values are serialized as JSON, `protoon` defines how they are serialized as TOON — a compact, human-readable format designed for LLM workflows.

Convert protocol buffer messages to [TOON](https://github.com/toon-format/spec) in Go. Ordinary message fields map directly to TOON values. ProtoJSON compatibility mode delegates FieldMask validation and conversion to ProtoJSON.

## Features

- **Direct conversion**: Uses `google.golang.org/protobuf/reflect/protoreflect` to inspect proto messages and build TOON data structures directly.
- **Tabular optimization**: Repeated proto messages with uniform schemas are automatically encoded in TOON's compact tabular form (`key[N]{field1,field2}:`).
- **Well-known types**: Supports `google.protobuf.Timestamp`, `Duration`, `Struct`, `Value`, `ListValue`, `FieldMask`, and `Any`.
- **Configurable**: Choose between enum numbers (default) or enum names, and optionally emit default/zero values.

## Installation

```bash
go get github.com/apstndb/protoon-go
```

## Usage

```go
package main

import (
    "fmt"
    "log"

    "github.com/apstndb/protoon-go"
    "google.golang.org/protobuf/types/known/timestamppb"
)

type Person struct {
    Name  string `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
    Age   int32  `protobuf:"varint,2,opt,name=age,proto3" json:"age,omitempty"`
}

func main() {
    p := &Person{Name: "Alice", Age: 30}

    b, err := protoon.Marshal(p)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(string(b))
    // Output:
    // name: Alice
    // age: 30
}
```

### Options

```go
// Emit enum names instead of numbers
b, err := protoon.MarshalOptions{EmitEnumNames: true}.Marshal(msg)

// Emit default/zero values so repeated messages stay in tabular form
b, err := protoon.MarshalOptions{EmitDefaultValues: true}.Marshal(msg)

// Forward TOON encoder options, such as the array delimiter.
b, err := protoon.MarshalOptions{
    EncoderOptions: []toon.EncoderOption{toon.WithDelimiter(toon.DelimiterPipe)},
}.Marshal(msg)
```

## How it works

1. `protoon` walks the `proto.Message` using `protoreflect.Message.Range` (or `Descriptor().Fields()` when `EmitDefaultValues` is set).
2. Each field value is mapped to plain Go values (`string`, `int64`, `float64`, `bool`, `[]any`, `map[string]any`, or `toon.Object`).
3. The resulting structure is passed to `toon.Marshal`, which applies TOON-specific optimizations such as tabular arrays.

The default field order follows protobuf reflection. `EmitDefaultValues` visits
fields in descriptor order. Integers outside the IEEE 754 safe integer range
are encoded as quoted decimal strings to preserve precision.

## License

MIT
