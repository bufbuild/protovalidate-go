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
	"fmt"
	"math"
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	examplev1 "buf.build/go/protovalidate/internal/gen/tests/example/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestDynamicRulesEndToEnd(t *testing.T) {
	t.Parallel()
	data := []struct {
		name string
		typ  *descriptorpb.FieldDescriptorProto_Type
		rule *validate.FieldRules
		info dynamicMessageTesterInfo
	}{
		{
			name: "int32_gt",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Int32: validate.Int32Rules_builder{Gt: proto.Int32(0)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfInt32(1),
				badValue:          protoreflect.ValueOfInt32(0),
				failedRuleID:      "int32.gt",
				failedRuleMessage: "must be greater than 0",
			},
		},
		{
			name: "uint64_gte",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_UINT64.Enum(),
			rule: validate.FieldRules_builder{
				Uint64: validate.UInt64Rules_builder{Gte: proto.Uint64(10)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfUint64(10),
				badValue:          protoreflect.ValueOfUint64(9),
				failedRuleID:      "uint64.gte",
				failedRuleMessage: "must be greater than or equal to 10",
			},
		},
		{
			name: "double_lt",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_DOUBLE.Enum(),
			rule: validate.FieldRules_builder{
				Double: validate.DoubleRules_builder{Lt: proto.Float64(100)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfFloat64(50),
				badValue:          protoreflect.ValueOfFloat64(100),
				failedRuleID:      "double.lt",
				failedRuleMessage: "must be less than 100",
			},
		},
		{
			name: "double_finite",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_DOUBLE.Enum(),
			rule: validate.FieldRules_builder{
				Double: validate.DoubleRules_builder{Finite: new(true)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfFloat64(50),
				badValue:          protoreflect.ValueOfFloat64(math.Inf(1)),
				failedRuleID:      "double.finite",
				failedRuleMessage: "must be finite",
			},
		},
		{
			name: "min_len",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
			rule: validate.FieldRules_builder{
				String: validate.StringRules_builder{MinLen: proto.Uint64(3)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfString("abc"),
				badValue:          protoreflect.ValueOfString("ab"),
				failedRuleID:      "string.min_len",
				failedRuleMessage: "must be at least 3 characters",
			},
		},
		{
			name: "prefix",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
			rule: validate.FieldRules_builder{
				String: validate.StringRules_builder{Prefix: new("hello")}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfString("hello world"),
				badValue:          protoreflect.ValueOfString("world"),
				failedRuleID:      "string.prefix",
				failedRuleMessage: "does not have prefix `hello`",
			},
		},
		{
			name: "bool_const",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_BOOL.Enum(),
			rule: validate.FieldRules_builder{
				Bool: validate.BoolRules_builder{Const: new(true)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfBool(true),
				badValue:          protoreflect.ValueOfBool(false),
				failedRuleID:      "bool.const",
				failedRuleMessage: "must equal true",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			msgType := newDynamicMessageType(t, "test.native", "TestMessage", &descriptorpb.FieldDescriptorProto{
				Name:    new("value"),
				Number:  proto.Int32(1),
				Type:    d.typ,
				Label:   descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Options: fieldOpts(d.rule),
			})
			d.info.msgType = msgType
			// first with CEL rules
			dynamicMessageTester(t, d.info, "value", false)
			// now with native rules to validate they produce identical results
			dynamicMessageTester(t, d.info, "value", true)
		})
	}
}

func TestDynamicRepeatedRulesEndToEnd(t *testing.T) {
	t.Parallel()
	data := []struct {
		name      string
		typ       *descriptorpb.FieldDescriptorProto_Type
		rule      *validate.FieldRules
		info      dynamicMessageTesterInfo
		goodValue []int32
		badValue  []int32
	}{
		{
			name: "repeated_min_items",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Repeated: validate.RepeatedRules_builder{MinItems: proto.Uint64(2)}.Build(),
			}.Build(),
			goodValue: []int32{1, 2, 3},
			badValue:  []int32{1},
			info: dynamicMessageTesterInfo{
				failedRuleID:      "repeated.min_items",
				failedRuleMessage: "must contain at least 2 item(s)",
			},
		},
		{
			name: "repeated_max_items",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Repeated: validate.RepeatedRules_builder{MaxItems: proto.Uint64(2)}.Build(),
			}.Build(),
			goodValue: []int32{1},
			badValue:  []int32{1, 2, 3},
			info: dynamicMessageTesterInfo{
				failedRuleID:      "repeated.max_items",
				failedRuleMessage: "must contain no more than 2 item(s)",
			},
		},
		{
			name: "repeated_unique",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Repeated: validate.RepeatedRules_builder{Unique: new(true)}.Build(),
			}.Build(),
			goodValue: []int32{1, 2, 3},
			badValue:  []int32{1, 2, 1},
			info: dynamicMessageTesterInfo{
				failedRuleID:      "repeated.unique",
				failedRuleMessage: "repeated value must contain unique items",
			},
		},
		{
			name: "repeated_unique_items",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Repeated: validate.RepeatedRules_builder{Unique: new(true), Items: validate.FieldRules_builder{Int32: validate.Int32Rules_builder{Gte: new(int32(2))}.Build()}.Build()}.Build(),
			}.Build(),
			goodValue: []int32{2, 4, 6},
			badValue:  []int32{2, 1, 3},
			info: dynamicMessageTesterInfo{
				failedRuleID:      "int32.gte",
				failedRuleMessage: "must be greater than or equal to 2",
			},
		},
		{
			name: "repeated_unique_max_items",
			typ:  descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			rule: validate.FieldRules_builder{
				Repeated: validate.RepeatedRules_builder{Unique: new(true), MaxItems: proto.Uint64(3), Items: validate.FieldRules_builder{Int32: validate.Int32Rules_builder{Gte: new(int32(2))}.Build()}.Build()}.Build(),
			}.Build(),
			goodValue: []int32{2, 4, 6},
			badValue:  []int32{2, 6, 3, 5},
			info: dynamicMessageTesterInfo{
				failedRuleID:      "repeated.max_items",
				failedRuleMessage: "must contain no more than 3 item(s)",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			msgType := newDynamicMessageType(t, "test.native", "TestMessage", &descriptorpb.FieldDescriptorProto{
				Name:    new("value"),
				Number:  proto.Int32(1),
				Type:    d.typ,
				Label:   descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum(),
				Options: fieldOpts(d.rule),
			})
			d.info.msgType = msgType
			// make lists
			template := dynamicpb.NewMessage(msgType.Descriptor())
			goodList := template.NewField(msgType.Descriptor().Fields().ByName("value"))
			for _, v := range d.goodValue {
				goodList.List().Append(protoreflect.ValueOfInt32(v))
			}
			d.info.goodValue = goodList
			badList := template.NewField(msgType.Descriptor().Fields().ByName("value"))
			for _, v := range d.badValue {
				badList.List().Append(protoreflect.ValueOfInt32(v))
			}
			d.info.badValue = badList

			// first with CEL rules
			dynamicMessageTester(t, d.info, "value", false)
			// now with native rules to validate they produce identical results
			dynamicMessageTester(t, d.info, "value", true)
		})
	}
}

func TestNativeEnum_EndToEnd(t *testing.T) {
	t.Parallel()
	// Build a proto with an enum field and const rule.
	enumDesc := &descriptorpb.EnumDescriptorProto{
		Name: new("TestEnum"),
		Value: []*descriptorpb.EnumValueDescriptorProto{
			{Name: new("UNSPECIFIED"), Number: proto.Int32(0)},
			{Name: new("VALUE_ONE"), Number: proto.Int32(1)},
			{Name: new("VALUE_TWO"), Number: proto.Int32(2)},
		},
	}
	data := []struct {
		name string
		rule *validate.FieldRules
		info dynamicMessageTesterInfo
	}{
		{
			name: "enum_const",
			rule: validate.FieldRules_builder{
				Enum: validate.EnumRules_builder{Const: proto.Int32(1)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfEnum(1),
				badValue:          protoreflect.ValueOfEnum(2),
				failedRuleID:      "enum.const",
				failedRuleMessage: "must equal 1",
			},
		},
		{
			name: "enum_in",
			rule: validate.FieldRules_builder{
				Enum: validate.EnumRules_builder{In: []int32{1, 2}}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				goodValue:         protoreflect.ValueOfEnum(1),
				badValue:          protoreflect.ValueOfEnum(3),
				failedRuleID:      "enum.in",
				failedRuleMessage: "must be in list [1, 2]",
			},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			msgType := newDynamicMessageTypeWithEnum(t, "test.native", "EnumMsg", enumDesc, &descriptorpb.FieldDescriptorProto{
				Name:     new("value"),
				Number:   proto.Int32(1),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(),
				TypeName: new(".test.native.TestEnum"),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Options:  fieldOpts(d.rule),
			})
			d.info.msgType = msgType
			// first with CEL rules
			dynamicMessageTester(t, d.info, "value", false)
			// now with native rules to validate they produce identical results
			dynamicMessageTester(t, d.info, "value", true)
		})
	}
}

func TestNativeMap_EndToEnd(t *testing.T) {
	t.Parallel()
	data := []struct {
		name    string
		rule    *validate.FieldRules
		info    dynamicMessageTesterInfo
		goodMap map[string]string
		badMap  map[string]string
	}{
		{
			name: "map_min_pairs",
			rule: validate.FieldRules_builder{
				Map: validate.MapRules_builder{MinPairs: proto.Uint64(2)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				failedRuleID:      "map.min_pairs",
				failedRuleMessage: "map must be at least 2 entries",
			},
			goodMap: map[string]string{"a": "1", "b": "2"},
			badMap:  map[string]string{"a": "1"},
		},
		{
			name: "map_max_pairs",
			rule: validate.FieldRules_builder{
				Map: validate.MapRules_builder{MaxPairs: proto.Uint64(2)}.Build(),
			}.Build(),
			info: dynamicMessageTesterInfo{
				failedRuleID:      "map.max_pairs",
				failedRuleMessage: "map must be at most 2 entries",
			},
			goodMap: map[string]string{"a": "1", "b": "2"},
			badMap:  map[string]string{"a": "1", "b": "2", "c": "3"},
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			t.Parallel()
			msgType := newDynamicMapMessageType(t, "test.native", "MapMsg",
				descriptorpb.FieldDescriptorProto_TYPE_STRING,
				descriptorpb.FieldDescriptorProto_TYPE_STRING,
				d.rule,
			)

			d.info.msgType = msgType

			template := dynamicpb.NewMessage(msgType.Descriptor())
			fd := msgType.Descriptor().Fields().ByName("entries")
			maker := func(m map[string]string) protoreflect.Value {
				mapField := template.NewField(fd)
				for k, v := range m {
					mapField.Map().Set(
						protoreflect.ValueOfString(k).MapKey(),
						protoreflect.ValueOfString(v),
					)
				}
				return mapField
			}
			// make a good map
			d.info.goodValue = maker(d.goodMap)
			// make a bad map
			d.info.badValue = maker(d.badMap)

			// first with CEL rules
			dynamicMessageTester(t, d.info, "entries", true)
			// now with native rules to validate they produce identical results
			dynamicMessageTester(t, d.info, "entries", false)
		})
	}
}

type dynamicMessageTesterInfo struct {
	msgType           protoreflect.MessageType
	goodValue         protoreflect.Value
	badValue          protoreflect.Value
	failedRuleID      string
	failedRuleMessage string
}

func dynamicMessageTester(t *testing.T, info dynamicMessageTesterInfo, fieldName protoreflect.Name, disableNativeRules bool) {
	t.Helper()
	options := []ValidatorOption{WithDisableLazy(), WithMessageDescriptors(info.msgType.Descriptor())}
	if disableNativeRules {
		options = append(options, WithDisableNativeRules())
	}
	validator, err := New(options...)
	require.NoError(t, err)

	passing := dynamicpb.NewMessage(info.msgType.Descriptor())
	passing.Set(info.msgType.Descriptor().Fields().ByName(fieldName), info.goodValue)
	require.NoError(t, validator.Validate(passing))

	failing := dynamicpb.NewMessage(info.msgType.Descriptor())
	failing.Set(info.msgType.Descriptor().Fields().ByName(fieldName), info.badValue)
	err = validator.Validate(failing)
	require.Error(t, err)
	var valErr *ValidationError
	require.ErrorAs(t, err, &valErr)
	require.Len(t, valErr.Violations, 1)
	assert.Equal(t, info.failedRuleID, valErr.Violations[0].Proto.GetRuleId())
	assert.Equal(t, info.failedRuleMessage, valErr.Violations[0].Proto.GetMessage())
}

// TestEnumCombinedRules validates that enum fields work correctly when
// multiple rules are active: native const/in/not_in (via processStandardRules)
// combined with native defined_only (via processEnumRules).
func TestEnumCombinedRules(t *testing.T) {
	t.Parallel()
	enumDesc := &descriptorpb.EnumDescriptorProto{
		Name: new("Status"),
		Value: []*descriptorpb.EnumValueDescriptorProto{
			{Name: new("STATUS_UNSPECIFIED"), Number: proto.Int32(0)},
			{Name: new("STATUS_ACTIVE"), Number: proto.Int32(1)},
			{Name: new("STATUS_INACTIVE"), Number: proto.Int32(2)},
		},
	}

	celExpression := []string{"this != 99 ? '' : 'must not be 99'"}
	celRules := []*validate.Rule{validate.Rule_builder{
		Id:         new("custom"),
		Message:    new("must be less than 10"),
		Expression: new("this < 10"),
	}.Build()}

	tests := []struct {
		name           string
		rules          *validate.EnumRules
		celExpression  []string
		cel            []*validate.Rule
		value          protoreflect.EnumNumber
		wantErr        bool
		violationCount int
		ruleIDs        []string // expected rule IDs in order
	}{
		// --- defined_only + in ---
		{
			name:    "defined_only+in/pass: defined and in list",
			rules:   validate.EnumRules_builder{DefinedOnly: new(true), In: []int32{1, 2}}.Build(),
			value:   1, // STATUS_ACTIVE: defined, in [1,2]
			wantErr: false,
		},
		{
			name:           "defined_only+in/fail_in_only: defined but not in list",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), In: []int32{1, 2}}.Build(),
			value:          0, // STATUS_UNSPECIFIED: defined, not in [1,2]
			wantErr:        true,
			violationCount: 1,
			ruleIDs:        []string{"enum.in"},
		},
		{
			name:           "defined_only+in/fail_both: undefined and not in list",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), In: []int32{1, 2}}.Build(),
			value:          99, // undefined, not in [1,2]
			wantErr:        true,
			violationCount: 2,
			ruleIDs:        []string{"enum.defined_only", "enum.in"},
		},

		// --- defined_only + const ---
		{
			name:    "defined_only+const/pass: defined and equals const",
			rules:   validate.EnumRules_builder{DefinedOnly: new(true), Const: proto.Int32(1)}.Build(),
			value:   1, // STATUS_ACTIVE: defined, equals 1
			wantErr: false,
		},
		{
			name:           "defined_only+const/fail_const_only: defined but wrong value",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), Const: proto.Int32(1)}.Build(),
			value:          2, // STATUS_INACTIVE: defined, but not 1
			wantErr:        true,
			violationCount: 1,
			ruleIDs:        []string{"enum.const"},
		},
		{
			name:           "defined_only+const/fail_both: undefined and wrong value",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), Const: proto.Int32(1)}.Build(),
			value:          99, // undefined, not 1
			wantErr:        true,
			violationCount: 2,
			ruleIDs:        []string{"enum.const", "enum.defined_only"},
		},

		// --- field-level cel_expression and cel alongside enum rules ---
		{
			name: "cel+const+defined_only+in+not_in/fail_all: field rules before enum rules",
			rules: validate.EnumRules_builder{
				Const:       proto.Int32(1),
				DefinedOnly: new(true),
				In:          []int32{1},
				NotIn:       []int32{99},
			}.Build(),
			celExpression:  celExpression,
			cel:            celRules,
			value:          99,
			wantErr:        true,
			violationCount: 6,
			ruleIDs: []string{
				celExpression[0], "custom", "enum.const", "enum.defined_only", "enum.in", "enum.not_in",
			},
		},
		{
			name:           "cel+defined_only/fail_all",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true)}.Build(),
			celExpression:  celExpression,
			cel:            celRules,
			value:          99,
			wantErr:        true,
			violationCount: 3,
			ruleIDs:        []string{celExpression[0], "custom", "enum.defined_only"},
		},
		{
			name:           "cel+in/fail_all",
			rules:          validate.EnumRules_builder{In: []int32{1}}.Build(),
			celExpression:  celExpression,
			cel:            celRules,
			value:          99,
			wantErr:        true,
			violationCount: 3,
			ruleIDs:        []string{celExpression[0], "custom", "enum.in"},
		},
		{
			name:          "cel+in/pass",
			rules:         validate.EnumRules_builder{In: []int32{1}}.Build(),
			celExpression: celExpression,
			cel:           celRules,
			value:         1,
			wantErr:       false,
		},

		// --- defined_only + not_in ---
		{
			name:    "defined_only+not_in/pass: defined and not in exclusion list",
			rules:   validate.EnumRules_builder{DefinedOnly: new(true), NotIn: []int32{0}}.Build(),
			value:   1, // STATUS_ACTIVE: defined, not in [0]
			wantErr: false,
		},
		{
			name:           "defined_only+not_in/fail_not_in_only: defined but in exclusion list",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), NotIn: []int32{0}}.Build(),
			value:          0, // STATUS_UNSPECIFIED: defined, but in [0]
			wantErr:        true,
			violationCount: 1,
			ruleIDs:        []string{"enum.not_in"},
		},
		{
			name:           "defined_only+not_in/fail_defined_only: undefined but not in exclusion list",
			rules:          validate.EnumRules_builder{DefinedOnly: new(true), NotIn: []int32{0}}.Build(),
			value:          99, // undefined, but 99 is not in [0]
			wantErr:        true,
			violationCount: 1,
			ruleIDs:        []string{"enum.defined_only"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			msgType := newDynamicMessageTypeWithEnum(t, "test.combined", "EnumCombined", enumDesc, &descriptorpb.FieldDescriptorProto{
				Name:     new("status"),
				Number:   proto.Int32(1),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(),
				TypeName: new(".test.combined.Status"),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Options: fieldOpts(validate.FieldRules_builder{
					Enum:          tt.rules,
					CelExpression: tt.celExpression,
					Cel:           tt.cel,
				}.Build()),
			})

			// Run with both CEL and native to verify identical results.
			for _, mode := range []bool{false, true} {
				t.Run(fmt.Sprintf("native=%v", !mode), func(t *testing.T) {
					options := []ValidatorOption{WithDisableLazy(), WithMessageDescriptors(msgType.Descriptor())}
					if mode {
						options = append(options, WithDisableNativeRules())
					}

					validator, err := New(options...)
					require.NoError(t, err)

					msg := dynamicpb.NewMessage(msgType.Descriptor())
					msg.Set(msgType.Descriptor().Fields().ByName("status"), protoreflect.ValueOfEnum(tt.value))

					err = validator.Validate(msg)
					if !tt.wantErr {
						require.NoError(t, err)
						return
					}
					require.Error(t, err)
					var valErr *ValidationError
					require.ErrorAs(t, err, &valErr)
					require.Len(t, valErr.Violations, tt.violationCount,
						"expected %d violations, got %d", tt.violationCount, len(valErr.Violations))
					for i, expectedID := range tt.ruleIDs {
						assert.Equal(t, expectedID, valErr.Violations[i].Proto.GetRuleId(),
							"violation[%d] rule ID mismatch", i)
					}

					failFastValidator, err := New(append(options, WithFailFast())...)
					require.NoError(t, err)
					assert.Equal(t, tt.ruleIDs[:1], violationRuleIDs(t, failFastValidator.Validate(msg)))
				})
			}
		})
	}
}

// The predefined extensions stay as unknown bytes, as they do for descriptors
// built without the extensions registered, so the native enum builder bails.
func TestEnumUnknownExtension(t *testing.T) {
	t.Parallel()
	enumDesc := &descriptorpb.EnumDescriptorProto{
		Name: new("Status"),
		Value: []*descriptorpb.EnumValueDescriptorProto{
			{Name: new("STATUS_UNSPECIFIED"), Number: proto.Int32(0)},
			{Name: new("STATUS_ACTIVE"), Number: proto.Int32(1)},
		},
	}
	tests := []struct {
		name        string
		definedOnly bool
		want        []string
	}{
		{
			name:        "const+defined_only",
			definedOnly: true,
			want: []string{
				"enum.const", "enum.defined_only", "enum.in", "enum.not_in", "enum.forbidden", "enum.in_or_zero",
			},
		},
		{
			name: "const",
			want: []string{"enum.const", "enum.in", "enum.not_in", "enum.forbidden", "enum.in_or_zero"},
		},
	}
	for i, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			knownRules := validate.EnumRules_builder{
				Const:       proto.Int32(1),
				DefinedOnly: new(test.definedOnly),
				In:          []int32{1},
				NotIn:       []int32{99},
			}.Build()
			proto.SetExtension(knownRules, examplev1.E_EnumForbidden, []int32{99})
			// in_or_zero reads rules.in, so CEL must see the rules native would clear.
			proto.SetExtension(knownRules, examplev1.E_InOrZero, true)
			data, err := proto.Marshal(knownRules)
			require.NoError(t, err)
			enumRules := &validate.EnumRules{}
			require.NoError(t, proto.UnmarshalOptions{Resolver: new(protoregistry.Types)}.Unmarshal(data, enumRules))

			pkg := fmt.Sprintf("test.unknownext%d", i)
			msgType := newDynamicMessageTypeWithEnum(t, pkg, "EnumUnknownExt", enumDesc, &descriptorpb.FieldDescriptorProto{
				Name:     new("status"),
				Number:   proto.Int32(1),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(),
				TypeName: new("." + pkg + ".Status"),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Options:  fieldOpts(validate.FieldRules_builder{Enum: enumRules}.Build()),
			})
			statusDesc := msgType.Descriptor().Fields().ByName("status")
			fieldRules, ok := proto.GetExtension(statusDesc.Options(), validate.E_Field).(*validate.FieldRules)
			require.True(t, ok)
			require.NotEmpty(t, fieldRules.GetEnum().ProtoReflect().GetUnknown(), "extension must be unknown bytes")
			require.Nil(t, tryBuildNativeEnumRules(base{}, proto.CloneOf(fieldRules.GetEnum()), statusDesc.Enum().Values()),
				"native enum builder must bail on unknown fields")

			msg := dynamicpb.NewMessage(msgType.Descriptor())
			msg.Set(statusDesc, protoreflect.ValueOfEnum(99))
			validMsg := dynamicpb.NewMessage(msgType.Descriptor())
			validMsg.Set(statusDesc, protoreflect.ValueOfEnum(1))
			for _, disableNative := range []bool{false, true} {
				opts := []ValidatorOption{WithMessageDescriptors(msgType.Descriptor())}
				if disableNative {
					opts = append(opts, WithDisableNativeRules())
				}
				val, err := New(opts...)
				require.NoError(t, err)
				assert.Equal(t, test.want, violationRuleIDs(t, val.Validate(msg)), "disableNative=%v", disableNative)
				require.NoError(t, val.Validate(validMsg), "disableNative=%v", disableNative)
				val, err = New(append(opts, WithFailFast())...)
				require.NoError(t, err)
				assert.Equal(t, []string{"enum.const"}, violationRuleIDs(t, val.Validate(msg)),
					"disableNative=%v", disableNative)
			}
			assert.NotEmpty(t, fieldRules.GetEnum().ProtoReflect().GetUnknown(),
				"building validators must not reparse the field's options")
			assert.True(t, fieldRules.GetEnum().HasConst(), "building validators must not clear the field's const")
		})
	}
}

// newDynamicMessageTypeWithEnum creates a dynamic message type that includes
// an enum type definition.
func newDynamicMessageTypeWithEnum(
	t testing.TB,
	pkg, name string,
	enumDesc *descriptorpb.EnumDescriptorProto,
	field *descriptorpb.FieldDescriptorProto,
) protoreflect.MessageType {
	t.Helper()

	file := &descriptorpb.FileDescriptorProto{
		Name:    new(pkg + "." + name + ".proto"),
		Package: new(pkg),
		Syntax:  new("proto3"),
		Dependency: []string{
			"buf/validate/validate.proto",
		},
		EnumType: []*descriptorpb.EnumDescriptorProto{enumDesc},
		MessageType: []*descriptorpb.DescriptorProto{{
			Name:  new(name),
			Field: []*descriptorpb.FieldDescriptorProto{field},
		}},
	}

	registry := newRegistryWithValidateProto(t)
	fd, err := protodesc.FileOptions{}.New(file, registry)
	require.NoError(t, err)

	desc := fd.Messages().ByName(protoreflect.Name(name))
	require.NotNil(t, desc)

	return dynamicpb.NewMessageType(desc)
}

// TestNativeRuleValueMatchesCEL is a differential test that validates the same
// failing message through the native evaluators and through CEL
// (WithDisableNativeRules), then asserts that every violation's RuleValue is
// identical between the two. The CEL path is the source of truth for the
// RuleValue contract, so any native evaluator that reports the wrong RuleValue
// (e.g. the field value instead of the rule value) is caught here.
func TestNativeRuleValueMatchesCEL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func(t testing.TB) (protoreflect.MessageType, *dynamicpb.Message)
	}{
		// numeric: const, in, not_in, comparison thresholds, finite.
		{"int32_const", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_INT32,
			validate.FieldRules_builder{Int32: validate.Int32Rules_builder{Const: proto.Int32(5)}.Build()}.Build(),
			protoreflect.ValueOfInt32(4))},
		{"int32_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_INT32,
			validate.FieldRules_builder{Int32: validate.Int32Rules_builder{In: []int32{1, 2, 3}}.Build()}.Build(),
			protoreflect.ValueOfInt32(9))},
		{"int32_not_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_INT32,
			validate.FieldRules_builder{Int32: validate.Int32Rules_builder{NotIn: []int32{7}}.Build()}.Build(),
			protoreflect.ValueOfInt32(7))},
		{"int32_gt", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_INT32,
			validate.FieldRules_builder{Int32: validate.Int32Rules_builder{Gt: proto.Int32(0)}.Build()}.Build(),
			protoreflect.ValueOfInt32(-1))},
		{"int32_gt_lt", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_INT32,
			validate.FieldRules_builder{Int32: validate.Int32Rules_builder{Gt: proto.Int32(0), Lt: proto.Int32(10)}.Build()}.Build(),
			protoreflect.ValueOfInt32(20))},
		{"double_finite", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_DOUBLE,
			validate.FieldRules_builder{Double: validate.DoubleRules_builder{Finite: new(true)}.Build()}.Build(),
			protoreflect.ValueOfFloat64(math.Inf(1)))},

		// string: const, in, not_in, prefix/suffix/contains/not_contains,
		// pattern, length (rune + byte), well-known format, well_known_regex.
		{"string_const", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Const: new("a")}.Build()}.Build(),
			protoreflect.ValueOfString("b"))},
		{"string_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{In: []string{"a", "b"}}.Build()}.Build(),
			protoreflect.ValueOfString("z"))},
		{"string_not_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{NotIn: []string{"z"}}.Build()}.Build(),
			protoreflect.ValueOfString("z"))},
		{"string_prefix", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Prefix: new("foo")}.Build()}.Build(),
			protoreflect.ValueOfString("bar"))},
		{"string_suffix", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Suffix: new("bar")}.Build()}.Build(),
			protoreflect.ValueOfString("foo"))},
		{"string_contains", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Contains: new("mid")}.Build()}.Build(),
			protoreflect.ValueOfString("absent"))},
		{"string_not_contains", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{NotContains: new("bad")}.Build()}.Build(),
			protoreflect.ValueOfString("badger"))},
		{"string_pattern", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Pattern: new("^[a-z]+$")}.Build()}.Build(),
			protoreflect.ValueOfString("123"))},
		{"string_min_len", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{MinLen: proto.Uint64(5)}.Build()}.Build(),
			protoreflect.ValueOfString("ab"))},
		{"string_min_bytes", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{MinBytes: proto.Uint64(5)}.Build()}.Build(),
			protoreflect.ValueOfString("ab"))},
		{"string_email", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Email: new(true)}.Build()}.Build(),
			protoreflect.ValueOfString("not-an-email"))},
		{"string_uuid", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{Uuid: new(true)}.Build()}.Build(),
			protoreflect.ValueOfString("not-a-uuid"))},
		{"string_well_known_regex", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
			validate.FieldRules_builder{String: validate.StringRules_builder{
				WellKnownRegex: validate.KnownRegex_KNOWN_REGEX_HTTP_HEADER_NAME.Enum(),
				Strict:         new(true),
			}.Build()}.Build(),
			protoreflect.ValueOfString("bad header"))},

		// bytes: const, in, not_in, length, prefix, well-known format.
		{"bytes_const", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{Const: []byte{0x01}}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x02}))},
		{"bytes_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{In: [][]byte{{0x01}, {0x02}}}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x09}))},
		{"bytes_not_in", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{NotIn: [][]byte{{0x07}}}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x07}))},
		{"bytes_min_len", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{MinLen: proto.Uint64(4)}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x01}))},
		{"bytes_prefix", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{Prefix: []byte{0x0a}}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x0b}))},
		{"bytes_ip", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BYTES,
			validate.FieldRules_builder{Bytes: validate.BytesRules_builder{Ip: new(true)}.Build()}.Build(),
			protoreflect.ValueOfBytes([]byte{0x01, 0x02, 0x03}))},

		// bool: const.
		{"bool_const", scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_BOOL,
			validate.FieldRules_builder{Bool: validate.BoolRules_builder{Const: new(true)}.Build()}.Build(),
			protoreflect.ValueOfBool(false))},

		// repeated: min_items/max_items (uint64) and unique (bool).
		{"repeated_min_items", repeatedRuleValueCase(
			validate.FieldRules_builder{Repeated: validate.RepeatedRules_builder{MinItems: proto.Uint64(3)}.Build()}.Build(),
			[]int32{1})},
		{"repeated_unique", repeatedRuleValueCase(
			validate.FieldRules_builder{Repeated: validate.RepeatedRules_builder{Unique: new(true)}.Build()}.Build(),
			[]int32{1, 1})},

		// enum: const, in, not_in.
		{"enum_const", enumRuleValueCase(
			validate.EnumRules_builder{Const: proto.Int32(1)}.Build(), 2)},
		{"enum_in", enumRuleValueCase(
			validate.EnumRules_builder{In: []int32{1, 2}}.Build(), 0)},
		{"enum_not_in", enumRuleValueCase(
			validate.EnumRules_builder{NotIn: []int32{0}}.Build(), 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			msgType, msg := tt.setup(t)
			native := violationsFor(t, msgType, msg, false)
			cel := violationsFor(t, msgType, msg, true)

			require.Len(t, native, len(cel), "violation count differs between CEL and native")
			for i := range native {
				assert.Equal(t, cel[i].Proto.GetRuleId(), native[i].Proto.GetRuleId(),
					"violation[%d] rule ID differs", i)
				assert.Equal(t, canonicalRuleValue(cel[i].RuleValue), canonicalRuleValue(native[i].RuleValue),
					"violation[%d] (%s) RuleValue differs between CEL and native",
					i, native[i].Proto.GetRuleId())
			}
		})
	}
}

// TestNativeHeaderValueNonStrictEmptyMatchesCEL guards against the native
// evaluator applying the header-name loose regex (which rejects "") to values.
func TestNativeHeaderValueNonStrictEmptyMatchesCEL(t *testing.T) {
	t.Parallel()
	msgType, msg := scalarRuleValueCase(descriptorpb.FieldDescriptorProto_TYPE_STRING,
		validate.FieldRules_builder{String: validate.StringRules_builder{
			WellKnownRegex: validate.KnownRegex_KNOWN_REGEX_HTTP_HEADER_VALUE.Enum(),
			Strict:         new(false),
		}.Build()}.Build(),
		protoreflect.ValueOfString(""))(t)
	for _, disableNativeRules := range []bool{false, true} {
		options := []ValidatorOption{WithMessageDescriptors(msgType.Descriptor())}
		if disableNativeRules {
			options = append(options, WithDisableNativeRules())
		}
		validator, err := New(options...)
		require.NoError(t, err)
		require.NoError(t, validator.Validate(msg), "disableNativeRules=%v", disableNativeRules)
	}
}

func scalarRuleValueCase(
	typ descriptorpb.FieldDescriptorProto_Type,
	rule *validate.FieldRules,
	bad protoreflect.Value,
) func(testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
	return func(t testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
		t.Helper()
		msgType := newDynamicMessageType(t, "test.rulevalue", "Msg", &descriptorpb.FieldDescriptorProto{
			Name:    new("value"),
			Number:  proto.Int32(1),
			Type:    typ.Enum(),
			Label:   descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Options: fieldOpts(rule),
		})
		msg := dynamicpb.NewMessage(msgType.Descriptor())
		msg.Set(msgType.Descriptor().Fields().ByName("value"), bad)
		return msgType, msg
	}
}

func repeatedRuleValueCase(
	rule *validate.FieldRules,
	bad []int32,
) func(testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
	return func(t testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
		t.Helper()
		msgType := newDynamicMessageType(t, "test.rulevalue", "Msg", &descriptorpb.FieldDescriptorProto{
			Name:    new("value"),
			Number:  proto.Int32(1),
			Type:    descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
			Label:   descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum(),
			Options: fieldOpts(rule),
		})
		msg := dynamicpb.NewMessage(msgType.Descriptor())
		list := msg.Mutable(msgType.Descriptor().Fields().ByName("value")).List()
		for _, v := range bad {
			list.Append(protoreflect.ValueOfInt32(v))
		}
		return msgType, msg
	}
}

func enumRuleValueCase(
	rule *validate.EnumRules,
	bad protoreflect.EnumNumber,
) func(testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
	return func(t testing.TB) (protoreflect.MessageType, *dynamicpb.Message) {
		t.Helper()
		enumDesc := &descriptorpb.EnumDescriptorProto{
			Name: new("Enum"),
			Value: []*descriptorpb.EnumValueDescriptorProto{
				{Name: new("ENUM_UNSPECIFIED"), Number: proto.Int32(0)},
				{Name: new("ENUM_A"), Number: proto.Int32(1)},
				{Name: new("ENUM_B"), Number: proto.Int32(2)},
			},
		}
		msgType := newDynamicMessageTypeWithEnum(t, "test.rulevalue", "Msg", enumDesc, &descriptorpb.FieldDescriptorProto{
			Name:     new("value"),
			Number:   proto.Int32(1),
			Type:     descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(),
			TypeName: new(".test.rulevalue.Enum"),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Options:  fieldOpts(validate.FieldRules_builder{Enum: rule}.Build()),
		})
		msg := dynamicpb.NewMessage(msgType.Descriptor())
		msg.Set(msgType.Descriptor().Fields().ByName("value"), protoreflect.ValueOfEnum(bad))
		return msgType, msg
	}
}

func violationsFor(
	t testing.TB,
	msgType protoreflect.MessageType,
	msg *dynamicpb.Message,
	disableNativeRules bool,
) []*Violation {
	t.Helper()
	options := []ValidatorOption{WithDisableLazy(), WithMessageDescriptors(msgType.Descriptor())}
	if disableNativeRules {
		options = append(options, WithDisableNativeRules())
	}
	validator, err := New(options...)
	require.NoError(t, err)

	err = validator.Validate(msg)
	require.Error(t, err)
	var valErr *ValidationError
	require.ErrorAs(t, err, &valErr)
	return valErr.Violations
}

func canonicalRuleValue(v protoreflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	switch val := v.Interface().(type) {
	case protoreflect.List:
		out := make([]any, val.Len())
		for i := range val.Len() {
			out[i] = canonicalRuleValue(val.Get(i))
		}
		return out
	case []byte:
		return string(val)
	case protoreflect.EnumNumber:
		return int64(val)
	default:
		return val
	}
}

// TestDynamicCELTypeReferences checks that CEL rules on dynamic descriptors
// can reference a type from another file by its fully qualified name.
func TestDynamicCELTypeReferences(t *testing.T) {
	t.Parallel()
	const levelHigh = "test.typeref.rules.Level.LEVEL_HIGH"
	predefinedOpts := &descriptorpb.FieldOptions{}
	proto.SetExtension(predefinedOpts, validate.E_Predefined, validate.PredefinedRules_builder{
		Cel: []*validate.Rule{validate.Rule_builder{
			Id:         new("not_high"),
			Expression: new("this != " + levelHigh),
		}.Build()},
	}.Build())
	registry := newRegistryWithValidateProto(t)
	rulesFile, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:       new("test/typeref/rules.proto"),
		Package:    new("test.typeref.rules"),
		Syntax:     new("proto2"),
		Dependency: []string{"buf/validate/validate.proto"},
		EnumType: []*descriptorpb.EnumDescriptorProto{{
			Name: new("Level"),
			Value: []*descriptorpb.EnumValueDescriptorProto{
				{Name: new("LEVEL_UNSPECIFIED"), Number: proto.Int32(0)},
				{Name: new("LEVEL_LOW"), Number: proto.Int32(1)},
				{Name: new("LEVEL_HIGH"), Number: proto.Int32(2)},
			},
		}},
		Extension: []*descriptorpb.FieldDescriptorProto{{
			Name:     new("not_high"),
			Number:   proto.Int32(50001),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Type:     descriptorpb.FieldDescriptorProto_TYPE_BOOL.Enum(),
			Extendee: new(".buf.validate.EnumRules"),
			Options:  predefinedOpts,
		}},
	}, registry)
	require.NoError(t, err)
	require.NoError(t, registry.RegisterFile(rulesFile))

	enumRules := &validate.EnumRules{}
	proto.SetExtension(enumRules, dynamicpb.NewExtensionType(rulesFile.Extensions().Get(0)), true)
	messageOpts := &descriptorpb.MessageOptions{}
	proto.SetExtension(messageOpts, validate.E_Message, validate.MessageRules_builder{
		Cel: []*validate.Rule{validate.Rule_builder{
			Id:         new("message_cel"),
			Expression: new("this.level != " + levelHigh),
		}.Build()},
	}.Build())
	levelField := func(opts *descriptorpb.FieldOptions) []*descriptorpb.FieldDescriptorProto {
		return []*descriptorpb.FieldDescriptorProto{{
			Name:     new("level"),
			Number:   proto.Int32(1),
			Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
			Type:     descriptorpb.FieldDescriptorProto_TYPE_ENUM.Enum(),
			TypeName: new(".test.typeref.rules.Level"),
			Options:  opts,
		}}
	}
	appFile, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:       new("test/typeref/app.proto"),
		Package:    new("test.typeref.app"),
		Syntax:     new("proto2"),
		Dependency: []string{"buf/validate/validate.proto", "test/typeref/rules.proto"},
		MessageType: []*descriptorpb.DescriptorProto{
			{
				Name:  new("Predefined"),
				Field: levelField(fieldOpts(validate.FieldRules_builder{Enum: enumRules}.Build())),
			},
			{
				Name: new("FieldCel"),
				Field: levelField(fieldOpts(validate.FieldRules_builder{
					Cel: []*validate.Rule{validate.Rule_builder{
						Id:         new("field_cel"),
						Expression: new("this != " + levelHigh),
					}.Build()},
				}.Build())),
			},
			{
				Name:    new("MessageCel"),
				Field:   levelField(nil),
				Options: messageOpts,
			},
		},
	}, registry)
	require.NoError(t, err)

	tests := []struct {
		message    protoreflect.Name
		wantRuleID string
	}{
		{message: "Predefined", wantRuleID: "not_high"},
		{message: "FieldCel", wantRuleID: "field_cel"},
		{message: "MessageCel", wantRuleID: "message_cel"},
	}
	for _, test := range tests {
		t.Run(string(test.message), func(t *testing.T) {
			t.Parallel()
			desc := appFile.Messages().ByName(test.message)
			levelDesc := desc.Fields().ByName("level")
			low := dynamicpb.NewMessage(desc)
			low.Set(levelDesc, protoreflect.ValueOfEnum(1))
			high := dynamicpb.NewMessage(desc)
			high.Set(levelDesc, protoreflect.ValueOfEnum(2))
			for _, disableNative := range []bool{false, true} {
				opts := []ValidatorOption{WithExtensionTypeResolver(dynamicpb.NewTypes(registry))}
				if disableNative {
					opts = append(opts, WithDisableNativeRules())
				}
				val, err := New(opts...)
				require.NoError(t, err)
				require.NoError(t, val.Validate(low), "disableNative=%v", disableNative)
				assert.Equal(t, []string{test.wantRuleID}, violationRuleIDs(t, val.Validate(high)),
					"disableNative=%v", disableNative)
			}
		})
	}
}
