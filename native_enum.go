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
	"fmt"
	"slices"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"google.golang.org/protobuf/reflect/protoreflect"
)

//nolint:gochecknoglobals
var (
	enumConstSite = makeRuleSite(enumRuleDescriptor, (*validate.EnumRules)(nil).ProtoReflect().Descriptor().Fields().ByName("const"), "enum.const", "")
	enumInSite    = makeRuleSite(enumRuleDescriptor, (*validate.EnumRules)(nil).ProtoReflect().Descriptor().Fields().ByName("in"), "enum.in", "")
	enumNotInSite = makeRuleSite(enumRuleDescriptor, (*validate.EnumRules)(nil).ProtoReflect().Descriptor().Fields().ByName("not_in"), "enum.not_in", "")
)

// tryBuildNativeEnumRules attempts to build a native Go evaluator for
// enum const/defined_only/in/not_in rules. Returns nil if the rules can't be
// handled natively.
func tryBuildNativeEnumRules(base base, rules *validate.EnumRules, values protoreflect.EnumValueDescriptors) evaluator {
	if rules == nil || !canBuildNativeEnumRules(rules) {
		return nil
	}

	hasRule := false

	var constVal *int32
	if rules.HasConst() {
		constVal = new(rules.GetConst())
		rules.ProtoReflect().Clear(enumConstSite.desc)
		hasRule = true
	}

	var definedOnly *definedEnum
	if rules.GetDefinedOnly() {
		definedOnly = &definedEnum{base: base, ValueDescriptors: values}
		rules.ProtoReflect().Clear(enumDefinedOnlyRuleDescriptor)
		hasRule = true
	}

	var inVals []int32
	if inVals = rules.GetIn(); len(inVals) > 0 {
		rules.ProtoReflect().Clear(enumInSite.desc)
		hasRule = true
	}

	var notInVals []int32
	if notInVals = rules.GetNotIn(); len(notInVals) > 0 {
		rules.ProtoReflect().Clear(enumNotInSite.desc)
		hasRule = true
	}

	if !hasRule {
		return nil
	}

	return &nativeEnumEval{
		base:        base,
		constVal:    constVal,
		definedOnly: definedOnly,
		inVals:      inVals,
		notInVals:   notInVals,
	}
}

// canBuildNativeEnumRules reports whether tryBuildNativeEnumRules can handle
// rules. Unknown fields are custom predefined rules, which CEL must evaluate
// against the complete rules message.
func canBuildNativeEnumRules(rules *validate.EnumRules) bool {
	return len(rules.ProtoReflect().GetUnknown()) == 0
}

var _ evaluator = (*nativeEnumEval)(nil)

// nativeEnumEval is a native Go evaluator for enum const/defined_only/in/not_in rules.
type nativeEnumEval struct {
	base
	constVal    *int32
	definedOnly *definedEnum
	inVals      []int32
	notInVals   []int32
}

type enumProcessor func(n *nativeEnumEval, val protoreflect.Value, enumVal int32) *Violation

//nolint:gochecknoglobals // slice of all the processors that are used, value never modified, effectively immutable
var enumProcessors = []enumProcessor{
	// const
	func(n *nativeEnumEval, val protoreflect.Value, enumVal int32) *Violation {
		if n.constVal != nil && enumVal != *n.constVal {
			return n.newViolation(enumConstSite,
				"enum.const", fmt.Sprintf("must equal %d", *n.constVal),
				val, protoreflect.ValueOfInt32(*n.constVal))
		}
		return nil
	},
	// defined_only
	func(n *nativeEnumEval, val protoreflect.Value, _ int32) *Violation {
		if n.definedOnly == nil {
			return nil
		}
		if valErr, ok := errors.AsType[*ValidationError](n.definedOnly.Evaluate(nil, val, nil)); ok {
			return valErr.Violations[0]
		}
		return nil
	},
	// in
	func(n *nativeEnumEval, val protoreflect.Value, enumVal int32) *Violation {
		if len(n.inVals) > 0 && !slices.Contains(n.inVals, enumVal) {
			return n.newViolation(enumInSite,
				"enum.in", "must be in list "+formatList(n.inVals),
				val, sliceToListValue(&validate.EnumRules{}, enumInSite.desc, n.inVals, protoreflect.ValueOfInt32))
		}
		return nil
	},
	// not_in
	func(n *nativeEnumEval, val protoreflect.Value, enumVal int32) *Violation {
		if len(n.notInVals) > 0 && slices.Contains(n.notInVals, enumVal) {
			return n.newViolation(enumNotInSite,
				"enum.not_in", "must not be in list "+formatList(n.notInVals),
				val, sliceToListValue(&validate.EnumRules{}, enumNotInSite.desc, n.notInVals, protoreflect.ValueOfInt32))
		}
		return nil
	},
}

func (n *nativeEnumEval) Evaluate(_ protoreflect.Message, val protoreflect.Value, cfg *validationConfig) error {
	enumVal := int32(val.Enum())

	var violations []*Violation

	for _, enumProcessor := range enumProcessors {
		violation := enumProcessor(n, val, enumVal)
		if violation != nil {
			violations = append(violations, violation)
			if cfg.limitReached(len(violations)) {
				break
			}
		}
	}

	if len(violations) > 0 {
		return &ValidationError{
			Violations: violations,
		}
	}
	return nil
}

func (n *nativeEnumEval) Tautology() bool {
	return false
}
