package analyzer

import (
	"testing"
	"github.com/google/uuid"
	"github.com/wyw14/cry-146/internal/model"
)

func TestFeedRevisionSeparatesLateAnalyzerSamples(t *testing.T) {
	state := New()
	oldRevision := uuid.New()
	currentRevision := uuid.New()
	state.BindFeed(currentRevision)
	calibration := state.Calibration()
	accepted := 0
	for _, at := range []int64{1, 2, 3} { if state.Add(model.Sample{ID: uuid.New(), FeedRevision: oldRevision, Calibration: calibration, At: at, Value: 0.99, Valid: true}) { accepted++ } }
	if accepted != 0 { t.Fatalf("accepted %d late samples from old feed revision", accepted) }
	if state.SampleCount() != 0 { t.Fatal("old feed samples entered current evidence window") }
	if _, ok := state.Proof(uuid.New()); ok { t.Fatal("old feed samples maintained current product proof") }
}
