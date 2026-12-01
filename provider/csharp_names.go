package provider

import (
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	tfshim "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfshim"
)

// applyCSharpNames renames, in the .NET SDK only, a top-level property that has its class's name: C# refuses a
// member named like its enclosing type, so a Certificate resource's certificate field (the PEM chain) can't be
// Certificate.Certificate. It is CertificateValue there, as Pulumi's own providers name such a property; every
// other SDK keeps certificate.
func applyCSharpNames(info *tfbridge.ProviderInfo) {
	for name, res := range info.Resources {
		if tf, ok := info.P.ResourcesMap().GetOk(name); ok {
			res.Fields = csharpClashes(className(name), tf.Schema(), res.Fields)
		}
	}
}

// csharpClashes adds a CSharpName to the field of each attribute whose PascalCase name is the class's, keeping
// any other override the field already has.
func csharpClashes(class string, schema tfshim.SchemaMap, fields map[string]*tfbridge.SchemaInfo) map[string]*tfbridge.SchemaInfo {
	schema.Range(func(attr string, _ tfshim.Schema) bool {
		if pascal(attr) != class {
			return true
		}
		if fields == nil {
			fields = map[string]*tfbridge.SchemaInfo{}
		}
		if fields[attr] == nil {
			fields[attr] = &tfbridge.SchemaInfo{}
		}
		fields[attr].CSharpName = class + "Value"
		return true
	})
	return fields
}
