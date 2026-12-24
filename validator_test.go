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
	"time"

	pb "buf.build/go/protovalidate/internal/gen/tests/example/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/sourcecontextpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestValidator_Validate(t *testing.T) {
	t.Parallel()

	t.Run("HasMsgExprs", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)

		tests := []struct {
			msg   *pb.HasMsgExprs
			exErr bool
		}{
			{
				pb.HasMsgExprs_builder{X: 2, Y: 43}.Build(),
				false,
			},
			{
				pb.HasMsgExprs_builder{X: 9, Y: 8}.Build(),
				true,
			},
		}

		for _, test := range tests {
			err := val.Validate(test.msg)
			if test.exErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		}
	})
}

func TestValidator_ValidateGlobal(t *testing.T) {
	t.Parallel()

	t.Run("HasMsgExprs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			msg   *pb.HasMsgExprs
			exErr bool
		}{
			{
				pb.HasMsgExprs_builder{X: 2, Y: 43}.Build(),
				false,
			},
			{
				pb.HasMsgExprs_builder{X: 9, Y: 8}.Build(),
				true,
			},
		}

		for _, test := range tests {
			err := Validate(test.msg)
			if test.exErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		}
	})
}

func TestGlobalValidator(t *testing.T) {
	t.Parallel()

	t.Run("HasMsgExprs", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			msg   *pb.HasMsgExprs
			exErr bool
		}{
			{
				pb.HasMsgExprs_builder{X: 2, Y: 43}.Build(),
				false,
			},
			{
				pb.HasMsgExprs_builder{X: 9, Y: 8}.Build(),
				true,
			},
		}

		for _, test := range tests {
			err := GlobalValidator.Validate(test.msg)
			if test.exErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		}
	})
}

func TestRecursive(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)

	selfRec := pb.SelfRecursive_builder{X: 123, Turtle: pb.SelfRecursive_builder{X: 456}.Build()}.Build()
	err = val.Validate(selfRec)
	require.NoError(t, err)

	loopRec := pb.LoopRecursiveA_builder{B: &pb.LoopRecursiveB{}}.Build()
	err = val.Validate(loopRec)
	require.NoError(t, err)
}

func TestValidator_ValidateOneof(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	oneofMessage := pb.MsgHasOneof_builder{X: new("foo")}.Build()
	err = val.Validate(oneofMessage)
	require.NoError(t, err)

	oneofMessage = pb.MsgHasOneof_builder{Y: new(int32(42))}.Build()
	err = val.Validate(oneofMessage)
	require.NoError(t, err)

	oneofMessage = pb.MsgHasOneof_builder{Msg: pb.HasMsgExprs_builder{X: 4, Y: 50}.Build()}.Build()
	err = val.Validate(oneofMessage)
	require.NoError(t, err)

	oneofMessage = &pb.MsgHasOneof{}
	err = val.Validate(oneofMessage)
	assert.Error(t, err)
}

func TestValidator_ValidateRepeatedFoo(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	repeatMessage := pb.MsgHasRepeated_builder{
		X: []float32{1, 2, 3},
		Y: []string{"foo", "bar"},
		Z: []*pb.HasMsgExprs{
			pb.HasMsgExprs_builder{
				X: 4,
				Y: 55,
			}.Build(),
			pb.HasMsgExprs_builder{
				X: 4,
				Y: 60,
			}.Build(),
		},
	}.Build()
	err = val.Validate(repeatMessage)
	require.NoError(t, err)
}

func TestValidator_ValidateMapFoo(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	mapMessage := pb.MsgHasMap_builder{
		Int32Map:   map[int32]int32{-1: 1, 2: 2},
		StringMap:  map[string]string{"foo": "foo", "bar": "bar", "baz": "baz"},
		MessageMap: map[int64]*pb.LoopRecursiveA{0: nil},
	}.Build()
	err = val.Validate(mapMessage)
	require.Error(t, err)
}

func TestValidator_Validate_TransitiveFieldRules(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.TransitiveFieldRule_builder{
		Mask: &fieldmaskpb.FieldMask{Paths: []string{"foo", "bar"}},
	}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}

func TestValidator_Validate_MultipleStepsTransitiveFieldRules(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.MultipleStepsTransitiveFieldRules_builder{
		Api: &apipb.Api{
			SourceContext: &sourcecontextpb.SourceContext{
				FileName: "path/file",
			},
		},
	}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}

func TestValidator_Validate_FieldOfTypeAny(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	simple := pb.Simple_builder{S: "foo"}.Build()
	anyFromSimple, err := anypb.New(simple)
	require.NoError(t, err)
	msg := pb.FieldOfTypeAny_builder{
		Any: anyFromSimple,
	}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}

func TestValidator_Validate_CelMapOnARepeated(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.CelMapOnARepeated_builder{Values: []*pb.CelMapOnARepeated_Value{
		pb.CelMapOnARepeated_Value_builder{Name: "foo"}.Build(),
		pb.CelMapOnARepeated_Value_builder{Name: "bar"}.Build(),
		pb.CelMapOnARepeated_Value_builder{Name: "baz"}.Build(),
	}}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
	msg.SetValues(append(msg.GetValues(), pb.CelMapOnARepeated_Value_builder{Name: "foo"}.Build()))
	err = val.Validate(msg)
	valErr := &ValidationError{}
	require.ErrorAs(t, err, &valErr)
}

func TestValidator_Validate_RepeatedItemCel(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.RepeatedItemCel_builder{Paths: []string{"foo"}}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
	msg.SetPaths(append(msg.GetPaths(), " bar"))
	err = val.Validate(msg)
	valErr := &ValidationError{}
	require.ErrorAs(t, err, &valErr)
	assert.Equal(t, "paths.no_space", valErr.Violations[0].Proto.GetRuleId())
	pathsFd := msg.ProtoReflect().Descriptor().Fields().ByName("paths")
	err = val.Validate(msg, WithFilter(FilterFunc(func(m protoreflect.Message, d protoreflect.Descriptor) bool {
		return !(m.Interface() == msg && d == pathsFd)
	})))
	require.NoError(t, err)
}

func TestWithMaxViolations(t *testing.T) {
	t.Parallel()
	messages := []proto.Message{
		pb.Int32RuleOrder_builder{Val: 3}.Build(),
		pb.HasMsgExprs_builder{X: 3}.Build(),
		pb.NestedRules_builder{
			Field:         &pb.AllRuleTypes{},
			RepeatedField: []*pb.AllRuleTypes{{}, {}},
			MapField:      map[string]*pb.AllRuleTypes{"key": {}},
		}.Build(),
		pb.MsgHasMap_builder{Int32Map: map[int32]int32{-1: 1}}.Build(),
	}
	for _, disableNative := range []bool{false, true} {
		var opts []ValidatorOption
		if disableNative {
			opts = append(opts, WithDisableNativeRules())
		}
		validator, err := New(opts...)
		require.NoError(t, err)
		for _, msg := range messages {
			var all *ValidationError
			require.ErrorAs(t, validator.Validate(msg), &all)
			require.Greater(t, len(all.Violations), 1)
			for limit := 1; limit <= len(all.Violations)+1; limit++ {
				var got *ValidationError
				require.ErrorAs(t, validator.Validate(msg, WithMaxViolations(limit)), &got)
				require.Len(t, got.Violations, min(limit, len(all.Violations)), "%T, limit %d", msg, limit)
				for i, violation := range got.Violations {
					assert.True(t, proto.Equal(all.Violations[i].Proto, violation.Proto), "%T, limit %d, violation %d", msg, limit, i)
				}
			}
		}
	}
}

func TestWithMaxViolationsStopsEvaluation(t *testing.T) {
	t.Parallel()
	validator, err := New(WithMaxViolations(2))
	require.NoError(t, err)
	valid := pb.BenchScalar_builder{X: 1}.Build()
	msg := pb.BenchRepeatedMessage_builder{X: []*pb.BenchScalar{{}, valid, {}, {}}}.Build()
	visited := 0
	filter := WithFilter(FilterFunc(func(_ protoreflect.Message, desc protoreflect.Descriptor) bool {
		if desc == valid.ProtoReflect().Descriptor() {
			visited++
		}
		return true
	}))
	require.Len(t, violationRuleIDs(t, validator.Validate(msg, filter)), 2)
	assert.Equal(t, 3, visited)
	require.Len(t, violationRuleIDs(t, validator.Validate(msg, WithFailFast())), 1)
	require.Len(t, violationRuleIDs(t, validator.Validate(msg, WithMaxViolations(0))), 3)
	require.Len(t, violationRuleIDs(t, validator.Validate(msg, WithFailFast(), WithMaxViolations(2))), 2)
	require.Len(t, violationRuleIDs(t, validator.Validate(msg)), 2)
	require.NoError(t, validator.Validate(valid))
}

func TestValidator_Validate_Filter(t *testing.T) {
	t.Parallel()

	t.Run("FilterField", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := &pb.Person{}
		err = val.Validate(msg)
		valErr := &ValidationError{}
		require.ErrorAs(t, err, &valErr)
		require.Len(t, valErr.Violations, 3)
		idFd := msg.ProtoReflect().Descriptor().Fields().ByName("id")
		err = val.Validate(msg, WithFilter(FilterFunc(func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
			return d == idFd
		})))
		require.ErrorAs(t, err, &valErr)
		require.Len(t, valErr.Violations, 1)
	})

	t.Run("NilFilter", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := &pb.Person{}
		err = val.Validate(msg, WithFilter(nil))
		valErr := &ValidationError{}
		require.ErrorAs(t, err, &valErr)
		require.Len(t, valErr.Violations, 3)
	})

	t.Run("FilterInvalid", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := &pb.InvalidRules{}
		err = val.Validate(msg)
		require.Error(t, err)
		err = val.Validate(msg, WithFilter(FilterFunc(
			func(_ protoreflect.Message, _ protoreflect.Descriptor) bool {
				return false
			},
		)))
		require.NoError(t, err)
	})

	t.Run("FilterNested", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.NestedRules_builder{
			Field:         &pb.AllRuleTypes{},
			RepeatedField: []*pb.AllRuleTypes{{}},
			MapField:      map[string]*pb.AllRuleTypes{"test": {}},
		}.Build()
		var descs []string
		err = val.Validate(msg, WithFilter(FilterFunc(
			func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
				descs = append(descs, string(d.FullName()))
				return false
			},
		)))
		require.Equal(t, []string{
			"tests.example.v1.NestedRules",
			"tests.example.v1.NestedRules.required_oneof",
			"tests.example.v1.NestedRules.field",
			"tests.example.v1.NestedRules.field2",
			"tests.example.v1.NestedRules.repeated_field",
			"tests.example.v1.NestedRules.map_field",
		}, descs)
		require.NoError(t, err)
		descs = []string{}
		err = val.Validate(msg, WithFilter(FilterFunc(
			func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
				descs = append(descs, string(d.FullName()))
				return true
			},
		)))
		require.Equal(t, []string{
			"tests.example.v1.NestedRules",
			"tests.example.v1.NestedRules.required_oneof",
			"tests.example.v1.NestedRules.field",
			"tests.example.v1.AllRuleTypes",
			"tests.example.v1.AllRuleTypes.required_oneof",
			"tests.example.v1.AllRuleTypes.field",
			"tests.example.v1.NestedRules.field2",
			"tests.example.v1.NestedRules.repeated_field",
			"tests.example.v1.AllRuleTypes",
			"tests.example.v1.AllRuleTypes.required_oneof",
			"tests.example.v1.AllRuleTypes.field",
			"tests.example.v1.NestedRules.map_field",
			"tests.example.v1.AllRuleTypes",
			"tests.example.v1.AllRuleTypes.required_oneof",
			"tests.example.v1.AllRuleTypes.field",
		}, descs)
		require.Error(t, err)
	})

	t.Run("FilterIncludeCompilationError", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.MixedValidInvalidRules_builder{
			StringFieldBoolRule: "foo",
			ValidStringRule:     "bar",
		}.Build()
		err = val.Validate(msg, WithFilter(FilterFunc(
			func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
				return d == msg.ProtoReflect().Descriptor().Fields().Get(0)
			},
		)))
		require.Error(t, err)
		compErr := &CompilationError{}
		require.ErrorAs(t, err, &compErr)
		valErr := &ValidationError{}
		require.NotErrorAs(t, err, &valErr)
	})

	t.Run("FilterExcludeCompilationError", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.MixedValidInvalidRules_builder{
			ValidStringRule:     "bar",
			StringFieldBoolRule: "foo",
		}.Build()
		err = val.Validate(msg, WithFilter(FilterFunc(
			func(_ protoreflect.Message, d protoreflect.Descriptor) bool {
				return d == msg.ProtoReflect().Descriptor().Fields().Get(1)
			},
		)))
		require.Error(t, err)
		compErr := &CompilationError{}
		require.NotErrorAs(t, err, &compErr)
		valErr := &ValidationError{}
		require.ErrorAs(t, err, &valErr)
		require.Len(t, valErr.Violations, 1)
	})
}

func TestValidator_ValidateCompilationError(t *testing.T) {
	t.Parallel()

	t.Run("CompilationErrorNoViolations", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := &pb.MismatchRules{}
		err = val.Validate(msg)
		require.Error(t, err)
		compErr := &CompilationError{}
		require.ErrorAs(t, err, &compErr)
		valErr := &ValidationError{}
		require.NotErrorAs(t, err, &valErr)
	})

	t.Run("CompilationErrorWithViolations", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.MixedValidInvalidRules_builder{
			StringFieldBoolRule: "foo",
			ValidStringRule:     "bar",
		}.Build()
		err = val.Validate(msg)
		require.Error(t, err)
		compErr := &CompilationError{}
		require.ErrorAs(t, err, &compErr)
		valErr := &ValidationError{}
		require.NotErrorAs(t, err, &valErr)
	})
}

func TestValidator_WithDisableLazy(t *testing.T) {
	t.Parallel()

	t.Run("no_evaluator_available", func(t *testing.T) {
		t.Parallel()
		val, err := New(
			WithDisableLazy(),
		)
		require.NoError(t, err)
		msg := &pb.Simple{}
		err = val.Validate(msg)
		compErr := &CompilationError{}
		require.ErrorAs(t, err, &compErr)
		require.ErrorContains(t, err, "no evaluator available for tests.example.v1.Simple")
	})
}

func TestValidator_WithMessages(t *testing.T) {
	t.Parallel()

	t.Run("defers_compile_error", func(t *testing.T) {
		t.Parallel()
		val, err := New(
			WithMessages(&pb.MismatchRules{}),
			WithDisableLazy(), // disable lazy to ensure pre-warmed descriptors are used
		)
		require.NoError(t, err)
		msg := &pb.MismatchRules{}
		err = val.Validate(msg)
		compErr := &CompilationError{}
		require.ErrorAs(t, err, &compErr)
		require.ErrorContains(t, err, "expected rule \"buf.validate.FieldRules.string\"")
	})
}

func TestValidator_WithNowFunc_Issue211(t *testing.T) {
	t.Parallel()

	nowFn := func() *timestamppb.Timestamp {
		return timestamppb.New(time.Now().Add(time.Hour))
	}

	msg := pb.Issue211_builder{
		Value: timestamppb.New(time.Now().Add(time.Minute)),
	}.Build()
	val, err := New()
	require.NoError(t, err)
	err = val.Validate(msg)
	require.NoError(t, err)
	err = val.Validate(msg, WithNowFunc(nowFn))
	require.Error(t, err)

	val, err = New(WithNowFunc(nowFn))
	require.NoError(t, err)
	err = val.Validate(msg)
	require.Error(t, err)
	err = val.Validate(msg, WithNowFunc(timestamppb.Now))
	require.NoError(t, err)
}

func TestValidator_MapFieldDescriptor_Issue322(t *testing.T) {
	t.Parallel()
	msg := pb.Issue322_builder{
		Value:  pb.Issue322Value_ISSUE322_VALUE_UNSPECIFIED,
		Values: map[string]pb.Issue322Value{"foo": pb.Issue322Value_ISSUE322_VALUE_UNSPECIFIED},
		Keys:   map[string]int32{"k": 1},
	}.Build()
	fieldDescriptors := msg.ProtoReflect().Descriptor().Fields()
	expectedDescriptors := map[string]protoreflect.FieldDescriptor{
		"value":         fieldDescriptors.ByName("value"),
		`values["foo"]`: fieldDescriptors.ByName("values").MapValue(),
		`keys["k"]`:     fieldDescriptors.ByName("keys").MapKey(),
	}

	// Native and CEL rules create violations in different code paths.
	validatorOptions := map[string][]ValidatorOption{
		"native": nil,
		"cel":    {WithDisableNativeRules()},
	}
	for name, options := range validatorOptions {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			validator, err := New(options...)
			require.NoError(t, err)
			err = validator.Validate(msg)
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.Len(t, validationErr.Violations, len(expectedDescriptors))
			violationsByPath := make(map[string]*Violation, len(validationErr.Violations))
			for _, violation := range validationErr.Violations {
				violationsByPath[FieldPathString(violation.Proto.GetField())] = violation
			}
			for path, expectedDescriptor := range expectedDescriptors {
				violation := violationsByPath[path]
				if !assert.NotNil(t, violation, "no violation for %s", path) {
					continue
				}
				if assert.NotNil(t, violation.FieldDescriptor, "%s violation has no field descriptor", path) {
					assert.Equal(t, expectedDescriptor.FullName(), violation.FieldDescriptor.FullName(), path)
				}
			}
		})
	}
}

func TestValidator_Validate_Issue141(t *testing.T) {
	t.Parallel()

	t.Run("FieldWithIssue", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := &pb.FieldWithIssue{}
		err = val.Validate(msg)
		var valErr *ValidationError
		require.ErrorAs(t, err, &valErr)
	})

	t.Run("OneTwo", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.OneTwo_builder{
			Field1: pb.F1_builder{
				Field: &pb.FieldWithIssue{},
			}.Build(),
		}.Build()
		err = val.Validate(msg)
		var valErr *ValidationError
		require.ErrorAs(t, err, &valErr)
	})

	t.Run("TwoOne", func(t *testing.T) {
		t.Parallel()
		val, err := New()
		require.NoError(t, err)
		msg := pb.TwoOne_builder{
			Field1: pb.F1_builder{
				Field: &pb.FieldWithIssue{},
			}.Build(),
		}.Build()
		err = val.Validate(msg)
		var valErr *ValidationError
		require.ErrorAs(t, err, &valErr)
	})
}

func TestValidator_Validate_Issue148(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.Issue148_builder{Test: new(int32(1))}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}

func TestValidator_Validate_Issue187(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.Issue187_builder{
		FalseField: new(false),
		TrueField:  new(true),
	}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}

func TestValidator_Validate_Issue307(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)

	t.Run("map/valid", func(t *testing.T) {
		t.Parallel()
		name := "child"
		msg := pb.SelfReferentialMap_builder{
			Name: &name,
			Children: map[string]*pb.SelfReferentialMap{
				"a": pb.SelfReferentialMap_builder{Name: &name}.Build(),
				"b": pb.SelfReferentialMap_builder{Name: &name}.Build(),
			},
		}.Build()
		err := val.Validate(msg)
		require.NoError(t, err)
	})

	t.Run("map/invalid", func(t *testing.T) {
		t.Parallel()
		name := "parent"
		msg := pb.SelfReferentialMap_builder{
			Name: &name,
			Children: map[string]*pb.SelfReferentialMap{
				"a": pb.SelfReferentialMap_builder{Name: &name}.Build(),
				"b": pb.SelfReferentialMap_builder{}.Build(), // no name
			},
		}.Build()
		err := val.Validate(msg)
		var valErr *ValidationError
		require.ErrorAs(t, err, &valErr)
	})

	t.Run("repeated/valid", func(t *testing.T) {
		t.Parallel()
		name := "child"
		msg := pb.SelfReferentialRepeated_builder{
			Name: &name,
			Children: []*pb.SelfReferentialRepeated{
				pb.SelfReferentialRepeated_builder{Name: &name}.Build(),
				pb.SelfReferentialRepeated_builder{Name: &name}.Build(),
			},
		}.Build()
		err := val.Validate(msg)
		require.NoError(t, err)
	})

	t.Run("repeated/invalid", func(t *testing.T) {
		t.Parallel()
		name := "parent"
		msg := pb.SelfReferentialRepeated_builder{
			Name: &name,
			Children: []*pb.SelfReferentialRepeated{
				pb.SelfReferentialRepeated_builder{Name: &name}.Build(),
				pb.SelfReferentialRepeated_builder{}.Build(), // no name
			},
		}.Build()
		err := val.Validate(msg)
		var valErr *ValidationError
		require.ErrorAs(t, err, &valErr)
	})
}

func TestValidator_Validate_Issue296(t *testing.T) {
	t.Parallel()
	val, err := New()
	require.NoError(t, err)
	msg := pb.Issue296_builder{
		Fm: &fieldmaskpb.FieldMask{
			Paths: []string{"a"},
		},
	}.Build()
	err = val.Validate(msg)
	require.NoError(t, err)
}
