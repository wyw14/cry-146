package feed

import (
	"context"
	"github.com/wyw14/cry-146/internal/model"
	"testing"
)

func TestSwitchClosesPreviousRoute(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Current.Prepare("A")
	if err := coordinator.Current.Activate(); err != nil {
		t.Fatal(err)
	}
	if err := coordinator.Switch(context.Background(), "B", model.NewCampaign("grade")); err != nil {
		t.Fatal(err)
	}
	if !coordinator.Previous.Isolated() {
		t.Fatal("previous route remains active")
	}
	if !coordinator.Current.Open {
		t.Fatal("new route is closed")
	}
}
