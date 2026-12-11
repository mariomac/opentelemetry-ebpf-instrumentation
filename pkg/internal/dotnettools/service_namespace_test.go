// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package dotnettools

import (
	_ "embed"
	"encoding/base64"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.opentelemetry.io/obi/pkg/appolly/app"
	"go.opentelemetry.io/obi/pkg/appolly/app/svc"
	"go.opentelemetry.io/obi/pkg/appolly/discover/exec"
	attr "go.opentelemetry.io/obi/pkg/export/attributes/names"
)

var (
	//go:embed testdata/Contoso.Orders.Api.dll.b64
	ordersAssembly string
	//go:embed testdata/Contoso.Billing.dll.b64
	billingAssembly string
)

func TestReadAssemblyIdentity(t *testing.T) {
	dir := t.TempDir()

	assert.Equal(t, assemblyIdentity{name: "Contoso.Orders.Api", company: "Acme Corp"},
		readAssemblyIdentity(writeAssembly(t, dir, "Contoso.Orders.Api.dll", ordersAssembly)))
	assert.Equal(t, assemblyIdentity{name: "Contoso.Billing", company: "Contoso.Billing"},
		readAssemblyIdentity(writeAssembly(t, dir, "Contoso.Billing.dll", billingAssembly)))

	notAssembly := filepath.Join(dir, "native.dll")
	writeDotnetFile(t, notAssembly, []byte("not a PE file"))
	assert.Empty(t, readAssemblyIdentity(notAssembly))
	assert.Empty(t, readAssemblyIdentity(filepath.Join(dir, "missing.dll")))
}

func TestServiceNamespace(t *testing.T) {
	dir := t.TempDir()
	orders := writeAssembly(t, dir, "Contoso.Orders.Api.dll", ordersAssembly)
	billing := writeAssembly(t, dir, "Contoso.Billing.dll", billingAssembly)
	missing := filepath.Join(dir, "missing.dll")

	for _, test := range []struct {
		name         string
		path         string
		fallbackName string
		want         string
	}{
		{name: "company", path: orders, fallbackName: "Contoso.Orders.Api", want: "Acme Corp"},
		{name: "default company falls back to root namespace", path: billing, fallbackName: "Contoso.Billing", want: "Contoso"},
		{name: "assembly name wins over process name", path: billing, fallbackName: "billing", want: "Contoso"},
		{name: "unreadable assembly uses process name", path: missing, fallbackName: "Fabrikam.Shipping", want: "Fabrikam"},
		{name: "undotted name has no namespace", path: missing, fallbackName: "dotnetserver"},
	} {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, serviceNamespace(test.path, test.fallbackName))
		})
	}
}

func TestResolveServiceNamespace(t *testing.T) {
	t.Run("dotnet host reads the entry assembly company", func(t *testing.T) {
		root := dotnetRoot(t)
		writeAssembly(t, filepath.Join(root, "app"), "Contoso.Orders.Api.dll", ordersAssembly)
		fileInfo := mockDotnetProcess(t, root, "/usr/bin/dotnet", []string{"Contoso.Orders.Api.dll"}, nil, nil)

		require.NoError(t, ResolveServiceMetadata(fileInfo, true))

		service := fileInfo.ServiceAttrs()
		assert.Equal(t, "Contoso.Orders.Api", service.UID.Name)
		assert.Equal(t, "Acme Corp", service.UID.Namespace)
	})

	t.Run("apphost reads the adjacent entry assembly", func(t *testing.T) {
		root := dotnetRoot(t)
		writeAssembly(t, filepath.Join(root, "app"), "Contoso.Billing.dll", billingAssembly)
		fileInfo := mockDotnetProcess(t, root, "/app/Contoso.Billing", nil, nil, nil)

		require.NoError(t, ResolveServiceMetadata(fileInfo, true))

		assert.Equal(t, "Contoso", fileInfo.ServiceAttrs().UID.Namespace)
	})

	t.Run("disabled inference keeps the namespace empty", func(t *testing.T) {
		root := dotnetRoot(t)
		writeAssembly(t, filepath.Join(root, "app"), "Contoso.Orders.Api.dll", ordersAssembly)
		fileInfo := mockDotnetProcess(t, root, "/usr/bin/dotnet", []string{"Contoso.Orders.Api.dll"}, nil, nil)

		require.NoError(t, ResolveServiceMetadata(fileInfo, false))

		assert.Empty(t, fileInfo.ServiceAttrs().UID.Namespace)
	})

	t.Run("explicit namespace is preserved", func(t *testing.T) {
		root := dotnetRoot(t)
		writeAssembly(t, filepath.Join(root, "app"), "Contoso.Orders.Api.dll", ordersAssembly)
		mockDotnetProcess(t, root, "/usr/bin/dotnet", []string{"Contoso.Orders.Api.dll"}, nil, nil)
		fileInfo := exec.New(exec.Init{
			Pid:        app.PID(1234),
			CmdExePath: "/usr/bin/dotnet",
			Service: svc.Attrs{
				UID:      svc.UID{Name: "orders", Namespace: "configured"},
				Metadata: map[attr.Name]string{serviceVersion: "1.0.0"},
			},
		})

		require.NoError(t, ResolveServiceMetadata(fileInfo, true))

		service := fileInfo.ServiceAttrs()
		assert.Equal(t, "orders", service.UID.Name)
		assert.Equal(t, "configured", service.UID.Namespace)
	})
}

func dotnetRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	return root
}

func writeAssembly(t *testing.T, dir, name, encoded string) string {
	t.Helper()
	contents, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	path := filepath.Join(dir, name)
	writeDotnetFile(t, path, contents)
	return path
}
