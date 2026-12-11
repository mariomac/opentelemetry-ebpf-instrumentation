# Assembly metadata fixtures for the .NET service namespace tests.
# Contoso.Orders.Api sets <Company>; Contoso.Billing keeps the SDK default, its assembly name.
all: Contoso.Orders.Api.dll.b64 Contoso.Billing.dll.b64

Contoso.Orders.Api.dll.b64: Assembly.cs assembly.csproj
	dotnet build --configuration Release --output bin/orders -p:BaseIntermediateOutputPath=bin/obj-orders/ \
		-p:AssemblyName=Contoso.Orders.Api "-p:Company=Acme Corp" assembly.csproj
	base64 --wrap=96 bin/orders/Contoso.Orders.Api.dll > $@

Contoso.Billing.dll.b64: Assembly.cs assembly.csproj
	dotnet build --configuration Release --output bin/billing -p:BaseIntermediateOutputPath=bin/obj-billing/ \
		-p:AssemblyName=Contoso.Billing assembly.csproj
	base64 --wrap=96 bin/billing/Contoso.Billing.dll > $@
