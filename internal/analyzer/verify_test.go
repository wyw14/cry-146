package analyzer

import (
	"testing"
	"github.com/google/uuid"
	"github.com/wyw14/cry-146/internal/model"
)

func TestAnalyzerCalibrationInvalidatesOnSpecWindow(t *testing.T) {
	state := New()
	feedRevision := uuid.New()
	state.BindFeed(feedRevision)
	calibration := state.Calibration()
	for _, at := range []int64{1, 2, 3} { if !state.Add(model.Sample{ID: uuid.New(), FeedRevision: feedRevision, Calibration: calibration, At: at, Value: 0.99, Valid: true}) { t.Fatal("sample rejected") } }
	if _, ok := state.Proof(uuid.New()); !ok { t.Fatal("initial evidence window incomplete") }
	state.Calibrate()
	if state.SampleCount() != 0 { t.Fatalf("calibration retained %d old samples", state.SampleCount()) }
	if _, ok := state.Proof(uuid.New()); ok { t.Fatal("calibration retained prior on-spec proof") }
}
