// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package dotnettools // import "go.opentelemetry.io/obi/pkg/internal/dotnettools"

import "github.com/microsoft/go-winmd/winmd"

// AttributeType returns the name and namespace of a custom attribute whose
// constructor is a member reference, as for attributes defined in other assemblies.
func AttributeType(md *winmd.Metadata, a winmd.CustomAttribute) (string, string, bool) {
	if a.Type.Tag != winmd.CustomAttributeType_MemberRef {
		return "", "", false
	}
	m, err := md.Tables.MemberRef.At(a.Type.Index)
	if err != nil || m.Name.String() != ".ctor" {
		return "", "", false
	}
	return MemberType(md, m)
}

// MemberType returns the name and namespace of the type that declares a member reference.
func MemberType(md *winmd.Metadata, m winmd.MemberRef) (string, string, bool) {
	switch m.Class.Tag {
	case winmd.MemberRefParent_TypeRef:
		t, err := md.Tables.TypeRef.At(m.Class.Index)
		if err != nil {
			return "", "", false
		}
		return t.Name.String(), t.Namespace.String(), true
	case winmd.MemberRefParent_TypeDef:
		t, err := md.Tables.TypeDef.At(m.Class.Index)
		if err != nil {
			return "", "", false
		}
		return t.Name.String(), t.Namespace.String(), true
	default:
		return "", "", false
	}
}
