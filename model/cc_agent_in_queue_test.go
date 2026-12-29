package model_test

import (
	"slices"
	"testing"

	"github.com/webitel/engine/model"
)

// Default responses must not depend on the description column of cc_agent_in_queue_view.
func TestAgentInQueue_DescriptionOnlyOnRequest(t *testing.T) {
	t.Parallel()

	var e model.AgentInQueue
	if !slices.Contains(e.AllowFields(), "description") {
		t.Error("description is not an allowed field")
	}

	if slices.Contains(e.DefaultFields(), "description") {
		t.Error("description is a default field")
	}
}
