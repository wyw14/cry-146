package service

import (
	"reflect"
	"testing"
)

func TestRecoveryLoadsColumnStateBeforeHeating(t *testing.T) {
	calls := make([]string, 0, 5)
	hook := func(name string) func() error { return func() error { calls = append(calls, name); return nil } }
	applied, err := RecoverOrdered(RecoveryHooks{LoadCampaign: hook("campaign"), LoadColumn: hook("column"), LoadFencing: hook("fencing"), LoadInterlocks: hook("interlocks"), StartControllers: hook("controllers")})
	if err != nil { t.Fatal(err) }
	expected := []string{"campaign", "column", "fencing", "interlocks", "controllers"}
	if !reflect.DeepEqual(calls, expected) { t.Fatalf("recovery calls out of order: %v", calls) }
	if !reflect.DeepEqual(applied, expected) { t.Fatalf("recovery application out of order: %v", applied) }
}
