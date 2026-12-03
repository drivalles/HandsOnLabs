package ldtelnyx_test

import (
	"fmt"
	ldtelnyx "ld-backend/internal/impl/back/telnyx"
	ldspec "ld-backend/internal/spec"
	"testing"
)

func TestListAvailableNumbersForReal(t *testing.T) {
	demo := ldtelnyx.NewTelnyxService(ldspec.TelnyxConfig{
		ApiKey: "KEY01A1A69A44F0EE6DCA91E33342D76673_b9noGW1oNWqdoMtRfpvJ2T",
	})
	numbers, err := demo.ListAvailableNumbers("561", 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, number := range numbers {
		fmt.Println(number)
	}
}
