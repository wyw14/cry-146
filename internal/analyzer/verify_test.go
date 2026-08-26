package analyzer

import (
	"testing"
	"github.com/google/uuid"
	"github.com/wyw14/cry-146/internal/model"
)

func TestOnSpecWindowBreaksOnAnalyzerGap(t *testing.T) {
	state := New()
	state.ConfigureWindow(3, 10)
	feedRevision := uuid.New()
	state.BindFeed(feedRevision)
	calibration := state.Calibration()
	for _, at := range []int64{1, 2, 20} {
		if !state.Add(model.Sample{ID: uuid.New(), FeedRevision: feedRevision, Calibration: calibration, At: at, Value: 0.99, Valid: true}) { t.Fatal("valid sample rejected") }
	}
	if state.SampleCount() != 1 { t.Fatalf("analysis gap retained %d samples", state.SampleCount()) }
	if _, ok := state.Proof(uuid.New()); ok { t.Fatal("on-spec proof survived an analyzer gap") }
}
