package provider

import "testing"

// C# refuses a member named like its class, so a property that has its resource's name is renamed in the .NET
// SDK only: a Certificate's certificate (the PEM chain) is CertificateValue there and certificate elsewhere.
func TestCSharpNamesAvoidTheClassName(t *testing.T) {
	info := Provider()
	field := info.Resources["betterstack_certificate"].Fields["certificate"]
	if field == nil || field.CSharpName != "CertificateValue" {
		t.Fatalf("certificate's C# name = %+v, want CertificateValue", field)
	}
	if field.Name != "" {
		t.Errorf("certificate keeps its name in the other SDKs, got %q", field.Name)
	}
	for tf, res := range info.Resources {
		for attr, f := range res.Fields {
			if f != nil && f.CSharpName != "" && pascal(attr) != className(tf) {
				t.Errorf("%s.%s renamed in C# without clashing with the class", tf, attr)
			}
		}
	}
}
