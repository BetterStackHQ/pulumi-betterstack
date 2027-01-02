package provider

import (
	"os"
	"testing"

	"github.com/betterstackhq/terraform-provider-betterstack/v3/pkg/testtemp"
)

func TestMain(m *testing.M) {
	os.Exit(testtemp.Run(m.Run))
}
