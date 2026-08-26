package analyzer

import (
	"github.com/google/uuid"
	"github.com/wyw14/cry-146/internal/model"
	"testing"
)

func TestWindowRejectsGenerationMismatch(t *testing.T) {
	window := NewWindow()
	calibration := uuid.New()
	feedRevision := uuid.New()
	window.Reset(calibration, feedRevision)
	if window.Add(model.Sample{Calibration: uuid.New(), FeedRevision: feedRevision, Valid: true, At: 1}) {
		t.Fatal("accepted another calibration")
	}
}
