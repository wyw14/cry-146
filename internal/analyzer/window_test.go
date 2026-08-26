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

func TestWindowReaccumulatesAfterInterruption(t *testing.T) {
	// A 15-minute analyzer outage (900s) exceeds the default 60s max gap.
	// The first qualified result after recovery must reset the trend so the
	// composition window re-accumulates from scratch instead of stitching
	// stale pre-outage samples onto the recovered result.
	window := NewWindow()
	calibration := uuid.New()
	feedRevision := uuid.New()
	window.Reset(calibration, feedRevision)
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 100}) {
		t.Fatal("rejected first in-range sample")
	}
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 130}) {
		t.Fatal("rejected second in-range sample")
	}
	if window.Complete() {
		t.Fatal("window completed before interruption with only two samples")
	}
	// First qualified sample 900s after the last one.
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 1030}) {
		t.Fatal("rejected recovered sample")
	}
	if window.Complete() {
		t.Fatal("window completed immediately after outage instead of re-accumulating")
	}
	samples := window.Samples()
	if len(samples) != 1 || samples[0].At != 1030 {
		t.Fatalf("window did not reset to the recovered sample, got %v", samples)
	}
}

func TestWindowKeepsTrendWithinGap(t *testing.T) {
	window := NewWindow()
	calibration := uuid.New()
	feedRevision := uuid.New()
	window.Reset(calibration, feedRevision)
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 100}) {
		t.Fatal("rejected first sample")
	}
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 130}) {
		t.Fatal("rejected second sample")
	}
	if !window.Add(model.Sample{Calibration: calibration, FeedRevision: feedRevision, Valid: true, At: 160}) {
		t.Fatal("rejected third sample")
	}
	if !window.Complete() {
		t.Fatal("window should be complete within the gap")
	}
}
