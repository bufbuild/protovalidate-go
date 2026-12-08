// Copyright 2023-2026 Buf Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package protovalidate

import (
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// A required member is evaluated even when unset, so it splits the members
// around it into separate runs. The violations must come out in field order.
func TestOneofMembersKeepFieldOrder(t *testing.T) {
	t.Parallel()

	desc := oneofMembersTestMessage(t)
	tests := []struct {
		set      protoreflect.Name
		want     []string
		failFast string
	}{
		{set: "a", want: []string{"a", "r", "p"}, failFast: "a"},
		{set: "c", want: []string{"r", "c", "p"}, failFast: "r"},
		{set: "", want: []string{"r", "p"}, failFast: "r"},
	}
	for _, test := range tests {
		msg := oneofMembersTestValue(desc, test.set)

		val, err := New()
		require.NoError(t, err)
		assert.Equal(t, test.want, violationFields(t, val.Validate(msg)), "set=%q", test.set)

		val, err = New(WithFailFast())
		require.NoError(t, err)
		assert.Equal(t, []string{test.failFast}, violationFields(t, val.Validate(msg)), "fail fast, set=%q", test.set)
	}
}

// A filter is consulted for every member of a oneof, including the unset ones.
func TestOneofMembersConsultFilter(t *testing.T) {
	t.Parallel()

	desc := oneofMembersTestMessage(t)
	val, err := New()
	require.NoError(t, err)
	var consulted []string
	filter := FilterFunc(func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
		if _, ok := d.(protoreflect.FieldDescriptor); ok {
			consulted = append(consulted, string(d.Name()))
		}
		return true
	})
	err = val.Validate(oneofMembersTestValue(desc, "c"), WithFilter(filter))
	assert.Equal(t, []string{"r", "c", "p"}, violationFields(t, err))
	assert.Equal(t, []string{"a", "r", "c", "p"}, consulted)
}

func oneofMembersTestValue(desc protoreflect.MessageDescriptor, set protoreflect.Name) *dynamicpb.Message {
	msg := dynamicpb.NewMessage(desc)
	if set != "" {
		msg.Set(desc.Fields().ByName(set), protoreflect.ValueOfString("x"))
	}
	msg.Set(desc.Fields().ByName("p"), protoreflect.ValueOfString("y"))
	return msg
}

// oneofMembersTestMessage returns a message with the oneof members a, r and c,
// of which r is required, followed by the field p. Every field must be at least
// 5 bytes long.
func oneofMembersTestMessage(t *testing.T) protoreflect.MessageDescriptor {
	t.Helper()

	minLen := func(required bool) *descriptorpb.FieldOptions {
		rules := validate.FieldRules_builder{
			String: validate.StringRules_builder{MinLen: proto.Uint64(5)}.Build(),
		}.Build()
		if required {
			rules.SetRequired(true)
		}
		return fieldOpts(rules)
	}
	field := func(name string, number int32, inOneof bool, opts *descriptorpb.FieldOptions) *descriptorpb.FieldDescriptorProto {
		fdp := &descriptorpb.FieldDescriptorProto{
			Name:    new(name),
			Number:  new(number),
			Type:    descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
			Label:   descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Options: opts,
		}
		if inOneof {
			fdp.OneofIndex = proto.Int32(0)
		}
		return fdp
	}
	file := &descriptorpb.FileDescriptorProto{
		Name:       new("test.oneof_members.proto"),
		Package:    new("test.oneof_members"),
		Syntax:     new("proto3"),
		Dependency: []string{"buf/validate/validate.proto"},
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: new("Message"),
			Field: []*descriptorpb.FieldDescriptorProto{
				field("a", 1, true, minLen(false)),
				field("r", 2, true, minLen(true)),
				field("c", 3, true, minLen(false)),
				field("p", 4, false, minLen(false)),
			},
			OneofDecl: []*descriptorpb.OneofDescriptorProto{{Name: new("o")}},
		}},
	}
	registry := new(protoregistry.Files)
	require.NoError(t, registry.RegisterFile(validate.File_buf_validate_validate_proto))
	fd, err := protodesc.FileOptions{}.New(file, registry)
	require.NoError(t, err)
	return fd.Messages().ByName("Message")
}

func violationFields(t *testing.T, err error) []string {
	t.Helper()
	var valErr *ValidationError
	require.ErrorAs(t, err, &valErr)
	fields := make([]string, 0, len(valErr.Violations))
	for _, violation := range valErr.Violations {
		fields = append(fields, FieldPathString(violation.Proto.GetField()))
	}
	return fields
}
