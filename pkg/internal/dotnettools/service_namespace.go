// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package dotnettools // import "go.opentelemetry.io/obi/pkg/internal/dotnettools"

import (
	"debug/pe"
	"strings"

	"github.com/microsoft/go-winmd/winmd"

	"go.opentelemetry.io/obi/pkg/internal/langtools"
)

const MaxAssemblyBytes int64 = 256 * 1024 * 1024

type assemblyIdentity struct {
	name    string
	company string
}

// serviceNamespace returns the entry assembly company, then the first segment
// of a dotted assembly name. The .NET SDK defaults Company to the assembly
// name, so that value carries no organization and is ignored.
func serviceNamespace(assemblyPath, fallbackName string) string {
	identity := readAssemblyIdentity(assemblyPath)
	if identity.name == "" {
		identity.name = fallbackName
	}
	if identity.company != "" && identity.company != identity.name {
		return identity.company
	}

	prefix, _, dotted := strings.Cut(identity.name, ".")
	if !dotted {
		return ""
	}
	return prefix
}

func readAssemblyIdentity(path string) assemblyIdentity {
	f, _ := langtools.OpenMetadataFile(path, MaxAssemblyBytes)
	if f == nil {
		return assemblyIdentity{}
	}
	defer f.Close()

	p, err := pe.NewFile(f)
	if err != nil {
		return assemblyIdentity{}
	}
	defer p.Close()

	md, err := winmd.New(p)
	if err != nil || md.Tables == nil {
		return assemblyIdentity{}
	}
	return assemblyIdentityFromMetadata(md)
}

func assemblyIdentityFromMetadata(md *winmd.Metadata) assemblyIdentity {
	assembly, err := md.Tables.Assembly.At(0)
	if err != nil {
		return assemblyIdentity{}
	}

	identity := assemblyIdentity{name: assembly.Name.String()}
	for a, err := range md.Tables.CustomAttribute.All() {
		if err != nil {
			break
		}
		if a.Parent.Tag != winmd.HasCustomAttribute_Assembly {
			continue
		}
		name, namespace, ok := AttributeType(md, a)
		if !ok || name != "AssemblyCompanyAttribute" || namespace != "System.Reflection" {
			continue
		}

		value, err := winmd.NewCustomAttributeDecoder(md).Decode(a)
		if err == nil && len(value.FixedArguments) == 1 {
			identity.company, _ = value.FixedArguments[0].Value.(string)
		}
		break
	}
	return identity
}
