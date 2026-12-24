// Writes each case's binary (.bin) and Go's protojson output (.json, and
// .defaults.json with EmitDefaultValues): what json_test.bx compares
// BinX's JSON with. Run by make.sh.
package main

import (
	"bytes"
	"encoding/json"
	"os"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func compact(b []byte) []byte {
	var out bytes.Buffer
	check(json.Compact(&out, b))
	return out.Bytes()
}

func main() {
	raw, err := os.ReadFile("shop.desc")
	check(err)
	var set descriptorpb.FileDescriptorSet
	check(proto.Unmarshal(raw, &set))
	files, err := protodesc.NewFiles(&set)
	check(err)
	types := dynamicpb.NewTypes(files)
	cases := [][2]string{
		{"full", "shop.v1.Order"},
		{"empty", "shop.v1.Order"},
		{"zeros", "shop.v1.Order"},
		{"box", "shop.old.Box"},
	}
	for _, c := range cases {
		d, err := files.FindDescriptorByName(protoreflect.FullName(c[1]))
		check(err)
		m := dynamicpb.NewMessage(d.(protoreflect.MessageDescriptor))
		text, err := os.ReadFile(c[0] + ".txt")
		check(err)
		check(prototext.UnmarshalOptions{Resolver: types, AllowPartial: true}.Unmarshal(text, m))
		b, err := proto.MarshalOptions{Deterministic: true, AllowPartial: true}.Marshal(m)
		check(err)
		check(os.WriteFile(c[0]+".bin", b, 0o644))
		j, err := protojson.MarshalOptions{Resolver: types, AllowPartial: true}.Marshal(m)
		check(err)
		check(os.WriteFile(c[0]+".json", append(compact(j), '\n'), 0o644))
		j, err = protojson.MarshalOptions{Resolver: types, AllowPartial: true, EmitDefaultValues: true}.Marshal(m)
		check(err)
		check(os.WriteFile(c[0]+".defaults.json", append(compact(j), '\n'), 0o644))
	}
	_ = protoregistry.GlobalTypes
}
