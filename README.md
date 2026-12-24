# protobuf

[Protocol Buffers](https://protobuf.dev) for [BinX](https://github.com/binx-lang/compiler), written in BinX: the wire format that gRPC, Google's APIs, OpenTelemetry and many services speak.

```sh
binx add github.com/binx-packages/protobuf
```

You rarely call this package yourself. `binx protoc`, built into the compiler, reads your `.proto` files and writes BinX code that uses it:

```sh
binx protoc proto/shop/order.proto -I proto -o src
```

```proto
syntax = "proto3";

package shop.v1;

message Order {
  string city = 1;
  int64 cents = 2;
  repeated string items = 3;
}
```

```
import order_pb

fn main() -> ! {
  let order = order_pb.Order(city: "Montreal", cents: 1299, items: ["poutine"])
  let bytes = order.encode()

  let back = order_pb.decode_order(bytes)
  print("{back.city}: {back.cents} cents")
}
```

What it does, in short:

- **Byte for byte what Google's protoc writes**, for every kind of field: the tests compare BinX's bytes with protoc's.
- **Every type**: int32, int64, uint32, uint64, sint32, sint64, fixed32, fixed64, sfixed32, sfixed64, float, double, bool, string, bytes, enums, messages, maps, oneofs, repeated fields packed or not, proto2 groups and defaults, proto3 `optional`.
- **Unknown fields kept**: a message read by a program built from an older `.proto` file is written back unchanged, new fields included, as protobuf requires.
- **Hostile input can't hurt**: a broken or malicious message is a failure with a clear message, never a crash. Lengths past the end, broken numbers, groups nested more than 100 deep and wrong wire types are all checked.
- **Proto3 JSON**, the canonical mapping, byte for byte what Go's protojson writes, well-known types included (see [JSON](#json)).
- **Every line of the package is run by its tests.**

## Contents

- [Generated code](#generated-code)
- [The wire format by hand](#the-wire-format-by-hand)
- [JSON](#json)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Testing](#testing)

## Generated code

`binx protoc file.proto [more.proto] [-I folder] [-o folder]` writes `<name>_pb.bx` for each file and every file it imports, Google's well-known types included (`google/protobuf/timestamp.proto` and the others ship with BinX: no protoc to install).

| In the .proto file | In BinX |
|---|---|
| `message Order` | `type Order`, with `encode()` and `decode_order(bytes) -> Order!` |
| `message Order { message Line }` | `type OrderLine` |
| `string city = 1;` (proto3) | `city: String = ""` |
| `optional int32 tip = 6;` | `tip: Int? = none` |
| `Money total = 9;` | `total: Money? = none` |
| `repeated Line lines = 3;` | `lines: List[OrderLine] = []` |
| `map<string, int64> stock = 4;` | `stock: Map[String, Int] = {}` |
| `enum Status { STATUS_PAID = 2; }` in `Order` | `enum OrderStatus` with case `OrderStatusPaid`, `number()`, `order_status_from_number(n)`, and `OrderStatusUnlisted(number)` for numbers the file doesn't list |
| `oneof payment { string card = 10; Money cash = 11; }` | `payment: OrderPayment? = none`, an enum with `OrderPaymentCard(value)` and `OrderPaymentCash(value)` |
| proto2 `[default = 10]` | `get_weight()`: the value, or 10 when it isn't set |
| a field named like a BinX word (`type`) | `type_` |

Every field has a default, so a message is built with only what it needs, by name: `Order(city: "Laval")`. Numbers: every whole-number type is an `Int` (a `uint64` above 2^63 - 1 reads as a negative `Int`, with the same bits), `float` and `double` are `Float`.

Reading follows protobuf's rules: the last value of a plain field wins, repeated fields add up, a message field that appears twice is merged, and a field stored with an unexpected wire type is kept as an unknown field, as Google's libraries do.

## The wire format by hand

For tools that read or write protobuf without a `.proto` file:

```
import protobuf

fn main() -> ! {
  var w = protobuf.writer()
  w.string(1, "Montreal")
  w.int(2, 1299)
  w.packed_int(3, [1, 2, 3])
  let bytes = w.done()

  for f in protobuf.fields(bytes) {
    match f.number {
      1 -> print(f.string())
      2 -> print(f.int())
      _ -> print("field {f.number}: {f.raw().len()} bytes")
    }
  }
}
```

- `protobuf.writer()` gives a `Writer`: `int`, `sint`, `bool`, `double`, `float`, `fixed64`, `fixed32`, `string`, `bytes`, `message`, `group`, the `packed_...` versions for lists, and `raw` for bytes already encoded. `done()` gives the bytes.
- `protobuf.fields(bytes)` gives each `Field` as stored: its `number`, its `wire` type, and a method per type to read it (`int()`, `int32()`, `uint32()`, `sint()`, `string()`, `bytes()`, `double()`, ..., and `ints()`, `doubles()`, ... for repeated fields, packed or not). `raw()` is the field as stored, key included.
- `protobuf.read_varint(bytes, at)` reads one varint.

## JSON

A `Registry` holds the messages, enums and services of some `.proto` files, read from their descriptors (what `protoc --descriptor_set_out` writes, or `file_descriptor()` in generated code). With it, any message turns into [proto3 JSON](https://protobuf.dev/programming-guides/json/) and back. [examples/json.bx](examples/json.bx), run with `binx run json.bx`:

```
import fs
import protobuf

// The files of a FileDescriptorSet (protoc --descriptor_set_out): field 1.
fn files_in(set: Bytes) -> List[Bytes]! {
  var files: List[Bytes] = []
  for f in protobuf.fields(set)? {
    files.push(f.bytes())
  }
  files
}

fn main() -> ! {
  let types = protobuf.registry(files_in(fs.read_bytes("../testdata/json/shop.desc")?)?)?

  // From JSON to the binary message, and back.
  let text = "\{\"city\": \"Montreal\", \"i64\": \"1437\", \"placed\": \"2026-12-21T09:30:00Z\", \"wait\": \"1.5s\", \"tags\": [\"poutine\"]\}"
  let order = types.from_json("shop.v1.Order", text)?
  print("{order.len()} bytes")
  print(types.to_json("shop.v1.Order", order)?)

  // The settings: field names as in the .proto file, defaults written out.
  var o = protobuf.json_options()
  o.proto_names = true
  let line = types.from_json("shop.v1.Line", "\{\"item\": \"bagel\"\}")?
  print(types.to_json_with("shop.v1.Line", line, o)?)
  o.emit_defaults = true
  print(types.to_json_with("shop.v1.Line", line, o)?)

  // Mistakes say where they are.
  match types.from_json("shop.v1.Order", "\{\"city\": 5\}") {
    ok(_) -> print("read")
    err(e) -> print(e.message)
  }
}
```

```
43 bytes
{"i64":"1437","city":"Montreal","tags":["poutine"],"placed":"2026-12-21T09:30:00Z","wait":"1.500s"}
{"item":"bagel"}
{"item":"bagel","cents":"0"}
protobuf JSON: field `city` is a string, not a number
```

- `protobuf.registry(descriptors)`: each `FileDescriptorProto` as bytes. The well-known types (Timestamp, Duration, Struct, Value, ListValue, the nine wrappers, FieldMask, Any, Empty) are always known.
- `to_json(type, bytes)` and `from_json(type, text)` give and take the canonical form; `to_json_with` and `from_json_with` take `JsonOptions`:

| Setting (`protobuf.json_options()`, then set) | What it does | Go's protojson |
|---|---|---|
| `emit_defaults` | Fields without presence are written even when they hold 0, "", false, [] or {} | `EmitDefaultValues` |
| `proto_names` | Names as the `.proto` file writes them (`order_id`), not lowerCamelCase | `UseProtoNames` |
| `enum_numbers` | Enums as numbers, not names | `UseEnumNumbers` |
| `ignore_unknown` | Reading skips fields and enum names the registry doesn't know | `DiscardUnknown` |
| `max_depth` (100) | How deep messages and JSON may nest | `RecursionLimit` |

- What the mapping does, as the spec says: 64-bit numbers as strings (either is read), `bytes` as base64 (standard or URL-safe read), `NaN`/`Infinity` as strings, enums by name (unknown numbers as numbers), `json_name` honoured, either name accepted when reading, `null` for a field means "not set" (and `google.protobuf.Value`'s null), oneofs set twice refused, duplicate keys refused, Timestamps in RFC 3339 between years 1 and 9999, Durations within ±10,000 years with 0, 3, 6 or 9 decimals, FieldMasks in lowerCamelCase, Any with `@type` and its message's fields (or `value` for the well-known types).
- `registry.message(name)`, `enum_info(name)` and `method("/pkg.Service/Method")` describe what the registry holds (fields, enum names, streaming, idempotency); `has(name)` says if it knows a type. `idempotency(method, level)` sets a method's `idempotency_level` (`protobuf.NO_SIDE_EFFECTS` or `IDEMPOTENT`), for descriptors that lost their method options.
- `protobuf.parse_json(text)` gives the JSON tree the reader uses (`JsonDoc`: `root()`, `node(at)`, `get(at, key)`), and `json_quote(text)` a JSON string with the escapes Go writes; the grpc package's Connect protocol uses both.

## Compared with Go and Rust

| | Go ([protobuf-go](https://github.com/protocolbuffers/protobuf-go)) | Rust ([prost](https://github.com/tokio-rs/prost)) | BinX |
|---|---|---|---|
| Code from .proto files | protoc + protoc-gen-go | build.rs + protoc | `binx protoc`, nothing to install |
| proto2 and proto3 | ✅ | ✅ | ✅ |
| Unknown fields kept | ✅ | ❌ (dropped) | ✅ |
| Open enums keep unknown numbers | ✅ | ✅ (as i32) | ✅ (`...Unlisted(number)`) |
| Well-known types | ✅ | ✅ (prost-types) | ✅ |
| Editions (`edition = "2023"`) | ✅ | ❌ | not yet: a clear error says so |
| JSON mapping, well-known types included | ✅ (protojson) | with pbjson | ✅ (`Registry.to_json` / `from_json`) |
| Descriptors at run time | ✅ (protoreflect, dynamicpb) | ❌ (prost-reflect add-on) | messages, enums and methods (`Registry`); no dynamic message type |
| Extensions (proto2) | ✅ | ❌ | kept as unknown fields |

## Testing

```sh
./test.sh
```

runs the tests and requires every line of the package to run. `testdata/make.sh` writes the files they compare with, from Google's protoc; run it to check against another protoc version. `testdata/json/make.sh` writes the JSON goldens with Go's protojson (`make.go`): the JSON tests compare BinX's output with them byte for byte, both ways and with every setting.

## License

[Apache License 2.0](LICENSE).
