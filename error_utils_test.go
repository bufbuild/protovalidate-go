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
	"errors"
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	pb "buf.build/go/protovalidate/internal/gen/tests/example/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestFieldPathElement(t *testing.T) {
	t.Parallel()

	t.Run("group field", func(t *testing.T) {
		t.Parallel()

		groupFieldDescriptor := (&pb.Proto2Group{}).ProtoReflect().Descriptor().Fields().ByName("optional")
		element := fieldPathElement(groupFieldDescriptor)
		require.NotNil(t, element)
		require.Equal(t, int32(1), element.GetFieldNumber())
		require.Equal(t, "optional", element.GetFieldName())
		require.Equal(t, descriptorpb.FieldDescriptorProto_TYPE_GROUP, element.GetFieldType())
	})
	t.Run("message field", func(t *testing.T) {
		t.Parallel()

		messageFieldDescriptor := (&descriptorpb.FileDescriptorProto{}).ProtoReflect().Descriptor().Fields().ByName("options")
		element := fieldPathElement(messageFieldDescriptor)
		require.NotNil(t, element)
		require.Equal(t, int32(8), element.GetFieldNumber())
		require.Equal(t, "options", element.GetFieldName())
		require.Equal(t, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, element.GetFieldType())
	})
	t.Run("extension field", func(t *testing.T) {
		t.Parallel()

		extensionTypeDescriptor := validate.E_Field.TypeDescriptor()
		element := fieldPathElement(extensionTypeDescriptor)
		require.NotNil(t, element)
		require.Equal(t, "[buf.validate.field]", element.GetFieldName())
		require.Equal(t, descriptorpb.FieldDescriptorProto_TYPE_MESSAGE, element.GetFieldType())
	})
}

func TestMerge(t *testing.T) {
	t.Parallel()

	t.Run("no errors", func(t *testing.T) {
		t.Parallel()
		next, err := mergeViolations(nil, nil, &validationConfig{maxViolations: 1})
		require.NoError(t, err)
		assert.NotNil(t, next)
		next, err = mergeViolations(nil, nil, &validationConfig{})
		require.NoError(t, err)
		assert.NotNil(t, next)
	})

	t.Run("no dst", func(t *testing.T) {
		t.Parallel()

		t.Run("non-validation", func(t *testing.T) {
			t.Parallel()
			someErr := errors.New("some error")
			next, err := mergeViolations(nil, someErr, &validationConfig{maxViolations: 1})
			assert.Equal(t, someErr, err)
			assert.Nil(t, next)
			next, err = mergeViolations(nil, someErr, &validationConfig{})
			assert.Equal(t, someErr, err)
			assert.Nil(t, next)
		})

		t.Run("validation", func(t *testing.T) {
			t.Parallel()
			exErr := &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build(),
			}}}
			next, err := mergeViolations(nil, exErr, &validationConfig{maxViolations: 1})
			var valErr *ValidationError
			require.ErrorAs(t, err, &valErr)
			assert.True(t, proto.Equal(exErr.ToProto(), valErr.ToProto()))
			assert.Nil(t, next)
			next, err = mergeViolations(nil, exErr, &validationConfig{})
			require.ErrorAs(t, err, &valErr)
			assert.True(t, proto.Equal(exErr.ToProto(), valErr.ToProto()))
			assert.NotNil(t, next)
		})
	})

	t.Run("merge", func(t *testing.T) {
		t.Parallel()

		t.Run("non-validation dst", func(t *testing.T) {
			t.Parallel()
			dstErr := errors.New("some error")
			srcErr := &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build(),
			}}}
			next, err := mergeViolations(dstErr, srcErr, &validationConfig{maxViolations: 1})
			assert.Equal(t, dstErr, err)
			assert.Nil(t, next)
			next, err = mergeViolations(dstErr, srcErr, &validationConfig{})
			assert.Equal(t, dstErr, err)
			assert.Nil(t, next)
		})

		t.Run("non-validation src", func(t *testing.T) {
			t.Parallel()
			dstErr := &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build(),
			}}}
			srcErr := errors.New("some error")
			next, err := mergeViolations(dstErr, srcErr, &validationConfig{maxViolations: 1})
			assert.Equal(t, srcErr, err)
			assert.Nil(t, next)
			next, err = mergeViolations(dstErr, srcErr, &validationConfig{})
			assert.Equal(t, srcErr, err)
			assert.Nil(t, next)
		})

		t.Run("validation", func(t *testing.T) {
			t.Parallel()

			dstErr := &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build(),
			}}}
			srcErr := &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("bar"),
				}.Build(),
			}}}
			exErr := &ValidationError{Violations: []*Violation{
				{Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build()},
				{Proto: validate.Violation_builder{
					RuleId: new("bar"),
				}.Build()},
			}}
			next, err := mergeViolations(dstErr, srcErr, &validationConfig{maxViolations: 1})
			var valErr *ValidationError
			require.ErrorAs(t, err, &valErr)
			assert.True(t, proto.Equal(exErr.ToProto(), valErr.ToProto()))
			assert.Nil(t, next)
			dstErr = &ValidationError{Violations: []*Violation{{
				Proto: validate.Violation_builder{
					RuleId: new("foo"),
				}.Build(),
			}}}
			next, err = mergeViolations(dstErr, srcErr, &validationConfig{})
			require.ErrorAs(t, err, &valErr)
			assert.True(t, proto.Equal(exErr.ToProto(), valErr.ToProto()))
			assert.NotNil(t, next)
		})
	})
}
