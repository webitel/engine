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

func u32(v uint32) *uint32 { return &v }

func sameLimit(a, b *uint32) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func (s *emailLimitsAgentStore) Get(context.Context, int64, int64) (*model.Agent, model.AppError) {
	return &model.Agent{Team: &model.Lookup{Id: 1}, ChatCount: 1, TaskCount: 1, EmailCount: u32(2), ExtraEmailCount: u32(3), EmailPostponedCount: u32(4)}, nil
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
			name                   string
			base, extra, postponed *uint32
			clearPostponed         bool
			wantBase               uint32
			wantExtra              uint32
			wantPostponed          *uint32
		}{
			{name: "omitted", wantBase: 2, wantExtra: 3, wantPostponed: u32(4)},
			{name: "zero base", base: &zero, wantBase: 0, wantExtra: 3, wantPostponed: u32(4)},
			{name: "zero Extra", extra: &zero, wantBase: 2, wantExtra: 0, wantPostponed: u32(4)},
			{name: "zero postponed", postponed: &zero, wantBase: 2, wantExtra: 3, wantPostponed: u32(0)},
			{name: "clear postponed", clearPostponed: true, wantBase: 2, wantExtra: 3, wantPostponed: nil},
			{name: "all", base: &five, extra: &zero, postponed: &five, wantBase: 5, wantExtra: 0, wantPostponed: u32(5)},
		} {
			if tc.clearPostponed && !patch {
				continue // only a Patch mask can remove the postponed limit
			}
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				agents := &emailLimitsAgentStore{}
				a := &App{Store: emailLimitsStore{agent: agents}}
				var err model.AppError
				if patch {
					_, err = a.PatchAgent(context.Background(), 1, 2, &model.AgentPatch{
						EmailCount: tc.base, ExtraEmailCount: tc.extra, EmailPostponedCount: tc.postponed,
						NoPostponedLimit: tc.clearPostponed,
					})
				} else {
					_, err = a.UpdateAgent(context.Background(), &model.Agent{
						Team: &model.Lookup{Id: 1}, ChatCount: 1, TaskCount: 1, EmailCount: tc.base, ExtraEmailCount: tc.extra, EmailPostponedCount: tc.postponed,
					})
				}
				if err != nil || agents.updated == nil {
					t.Fatalf("update failed: %v", err)
				}
				if got := agents.updated; *got.EmailCount != tc.wantBase || *got.ExtraEmailCount != tc.wantExtra || !sameLimit(got.EmailPostponedCount, tc.wantPostponed) {
					t.Fatalf("Email limits = %d/%d/%v, want %d/%d/%v", *got.EmailCount, *got.ExtraEmailCount, got.EmailPostponedCount,
						tc.wantBase, tc.wantExtra, tc.wantPostponed)
				}
			})
		}
	}
}
