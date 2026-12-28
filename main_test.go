package main

import (
	"testing"

	"gorm.io/gorm/clause"
)

// GORM_REPO: https://github.com/go-gorm/gorm.git
// GORM_BRANCH: master
// TEST_DRIVERS: sqlite

func TestGORM(t *testing.T) {
	for _, columns := range [][]clause.Column{nil, {}, make([]clause.Column, 0, 2)} {
		stmt := DB.Clauses(
			clause.Returning{Columns: columns},
			clause.Returning{Columns: []clause.Column{{Name: "amount"}}},
		).Statement
		stmt.Build("RETURNING")
		if got := stmt.SQL.String(); got != "RETURNING *" {
			t.Errorf("nil=%t cap=%d: got %q, want RETURNING *", columns == nil, cap(columns), got)
		}
	}
}
