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

import "google.golang.org/protobuf/reflect/protoreflect"

// oneofMembers evaluates consecutive members of a oneof. At most one of them
// is set, so without a filter it asks the message which one that is instead of
// checking the presence of each member.
type oneofMembers struct {
	// Descriptor is the oneof the members belong to.
	Descriptor protoreflect.OneofDescriptor
	// Fields are the members in declaration order.
	Fields messageEvaluators
	// ByNumber holds the members by field number.
	ByNumber map[protoreflect.FieldNumber]*field
}

func (o *oneofMembers) append(member *field) {
	o.Fields = append(o.Fields, member)
	o.ByNumber[member.Value.Descriptor.Number()] = member
}

func (o *oneofMembers) Evaluate(_ protoreflect.Message, val protoreflect.Value, cfg *validationConfig) error {
	return o.EvaluateMessage(val.Message(), cfg)
}

func (o *oneofMembers) EvaluateMessage(msg protoreflect.Message, cfg *validationConfig) error {
	// A filter is consulted for every member, set or not.
	if cfg.filter != nil {
		return o.Fields.EvaluateMessage(msg, cfg)
	}
	set := msg.WhichOneof(o.Descriptor)
	if set == nil {
		return nil
	}
	member := o.ByNumber[set.Number()]
	if member == nil {
		return nil
	}
	return member.EvaluateMessage(msg, cfg)
}

func (o *oneofMembers) Tautology() bool {
	return false
}

var _ messageEvaluator = (*oneofMembers)(nil)
