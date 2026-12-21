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
- **Every line of the package is run by its tests.**

## Contents

- [Generated code](#generated-code)
- [The wire format by hand](#the-wire-format-by-hand)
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

## Compared with Go and Rust

| | Go ([protobuf-go](https://github.com/protocolbuffers/protobuf-go)) | Rust ([prost](https://github.com/tokio-rs/prost)) | BinX |
|---|---|---|---|
| Code from .proto files | protoc + protoc-gen-go | build.rs + protoc | `binx protoc`, nothing to install |
| proto2 and proto3 | ✅ | ✅ | ✅ |
| Unknown fields kept | ✅ | ❌ (dropped) | ✅ |
| Open enums keep unknown numbers | ✅ | ✅ (as i32) | ✅ (`...Unlisted(number)`) |
| Well-known types | ✅ | ✅ (prost-types) | ✅ |
| Editions (`edition = "2023"`) | ✅ | ❌ | not yet: a clear error says so |
| JSON mapping | ✅ (protojson) | with pbjson | not yet |
| Reflection, descriptors at run time | ✅ | ❌ | not yet |
| Extensions (proto2) | ✅ | ❌ | kept as unknown fields |

## Testing

```sh
./test.sh
```

runs the tests and requires every line of the package to run. `testdata/make.sh` writes the files they compare with, from Google's protoc; run it to check against another protoc version.

## License

[Apache License 2.0](LICENSE).
