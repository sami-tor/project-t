package validation

import (
	"testing"

	"github.com/project-t/projectt/internal/types"
)

func BenchmarkValidateIOC(b *testing.B) {
	cases := []struct {
		name    string
		iocType types.IOCType
		value   string
	}{
		{"ipv4", types.IOCTypeIPv4, "192.0.2.1"},
		{"domain", types.IOCTypeDomain, "mail.example.com"},
		{"email", types.IOCTypeEmail, "first.last@example.com"},
		{"sha256", types.IOCTypeSHA256, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
	}
	for _, bc := range cases {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := ValidateIOC(bc.iocType, bc.value); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkValidateDomain(b *testing.B) {
	domains := []string{
		"example.com",
		"mail.example.com",
		"a.b.c.d.example.com",
	}
	for _, d := range domains {
		b.Run(d, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := ValidateDomain(d); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkValidateEmail(b *testing.B) {
	emails := []string{
		"user@example.com",
		"first.last+tag@mail.example.com",
	}
	for _, e := range emails {
		b.Run(e, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if err := ValidateEmail(e); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkValidateIPv4(b *testing.B) {
	ip := "192.0.2.1"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := ValidateIPv4(ip); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkIsLowercaseHex(b *testing.B) {
	hex := "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if !IsLowercaseHex(hex) {
			b.Fatal("expected true")
		}
	}
}
