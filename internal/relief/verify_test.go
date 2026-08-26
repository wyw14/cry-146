package relief

import (
	"errors"
	"testing"
	"github.com/wyw14/cry-146/internal/model"
)

func TestShutdownPreservesReliefValveTimeout(t *testing.T) {
	reliefErr := errors.New("relief valve timeout")
	result := CombineShutdown(reliefErr, nil, model.Relief{Valve: "flare", TimedOut: true, Released: false, Pressure: 2.4}, true)
	if !errors.Is(result.Error(), reliefErr) { t.Fatalf("shutdown lost relief error: %v", result.Error()) }
	if result.Depressurized || result.Safe() { t.Fatal("shutdown reported safe while pressure remained") }
	if !result.SteamClosed { t.Fatal("successful steam closure was not retained") }
}
