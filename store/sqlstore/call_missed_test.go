package sqlstore

import (
	"strings"
	"testing"
)

func TestUnseenMissedCalls_Conditions(t *testing.T) {
	t.Parallel()

	query := norm(unseenMissedCalls)

	tests := map[string]string{
		"only the caller's domain":    "t.domain_id = :DomainId",
		"only the caller's calls":     "t.user_id = :UserId",
		"only the last 7 days":        "t.created_at > now() - interval '7 days'",
		"only calls after the mark":   "t.stored_at > coalesce((select s.seen_at",
		"answered parent of the call": "where p.id = t.parent_id and p.domain_id = t.domain_id and p.bridged_at notnull) parent_bridged",
		"same filter as the list":     "and bridged_at isnull and direction = 'inbound' and not hide_missed is true and not parent_bridged",
	}

	for name, fragment := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if !strings.Contains(query, fragment) {
				t.Fatalf("query has no %q:\n%s", fragment, query)
			}
		})
	}
}

func TestMarkMissedCallsSeen_Conditions(t *testing.T) {
	t.Parallel()

	query := norm(markMissedCallsSeen)

	tests := map[string]string{
		"marks the counted calls":         norm(unseenMissedCalls),
		"mark is the last stored call":    "select :DomainId::int8, :UserId::int8, max(u.stored_at) from unseen u",
		"no mark without unseen calls":    "having count(*) > 0",
		"mark never moves back":           "set seen_at = greatest(s.seen_at, excluded.seen_at)",
		"returns the number of the calls": "select count(*) from unseen",
	}

	for name, fragment := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if !strings.Contains(query, fragment) {
				t.Fatalf("query has no %q:\n%s", fragment, query)
			}
		})
	}
}
