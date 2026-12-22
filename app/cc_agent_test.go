package app

import (
	"context"
	"testing"

	"github.com/webitel/engine/model"
	"github.com/webitel/engine/store"
)

type emailLimitsStore struct {
	store.Store
	agent store.AgentStore
}

func (s emailLimitsStore) Agent() store.AgentStore { return s.agent }

type emailLimitsAgentStore struct {
	store.AgentStore
	updated *model.Agent
}

func (s *emailLimitsAgentStore) Get(context.Context, int64, int64) (*model.Agent, model.AppError) {
	return &model.Agent{Team: &model.Lookup{Id: 1}, ChatCount: 1, TaskCount: 1, EmailCount: model.NewUint32(2), ExtraEmailCount: model.NewUint32(3)}, nil
}

func (s *emailLimitsAgentStore) Update(_ context.Context, a *model.Agent) (*model.Agent, model.AppError) {
	s.updated = a
	return a, nil
}

func TestAgentUpdateAndPatchApplyEmailLimits(t *testing.T) {
	zero, five := uint32(0), uint32(5)
	for _, patch := range []bool{false, true} {
		method := "Update"
		if patch {
			method = "Patch"
		}
		for _, tc := range []struct {
			name        string
			base, extra *uint32
			wantBase    uint32
			wantExtra   uint32
		}{
			{name: "omitted", wantBase: 2, wantExtra: 3},
			{name: "zero base", base: &zero, wantBase: 0, wantExtra: 3},
			{name: "zero Extra", extra: &zero, wantBase: 2, wantExtra: 0},
			{name: "both", base: &five, extra: &zero, wantBase: 5, wantExtra: 0},
		} {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				agents := &emailLimitsAgentStore{}
				a := &App{Store: emailLimitsStore{agent: agents}}
				var err model.AppError
				if patch {
					_, err = a.PatchAgent(context.Background(), 1, 2, &model.AgentPatch{
						EmailCount: tc.base, ExtraEmailCount: tc.extra,
					})
				} else {
					_, err = a.UpdateAgent(context.Background(), &model.Agent{
						Team: &model.Lookup{Id: 1}, ChatCount: 1, TaskCount: 1, EmailCount: tc.base, ExtraEmailCount: tc.extra,
					})
				}
				if err != nil || agents.updated == nil {
					t.Fatalf("update failed: %v", err)
				}
				if got := agents.updated; *got.EmailCount != tc.wantBase || *got.ExtraEmailCount != tc.wantExtra {
					t.Fatalf("Email limits = %d/%d, want %d/%d", *got.EmailCount, *got.ExtraEmailCount, tc.wantBase, tc.wantExtra)
				}
			})
		}
	}
}
