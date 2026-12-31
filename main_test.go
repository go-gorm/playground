package main

import (
	"testing"

	"gorm.io/gorm/clause"
)

// GORM_REPO: https://github.com/go-gorm/gorm.git
// GORM_BRANCH: master
// TEST_DRIVERS: sqlite, postgres

type ReturningItem struct {
	ID        string `gorm:"primaryKey"`
	Name      string
	ServerTag string `gorm:"->;default:'from-db'"`
}

func TestGORM(t *testing.T) {
	if err := DB.Migrator().DropTable(&ReturningItem{}); err != nil {
		t.Fatalf("drop table failed: %v", err)
	}
	if err := DB.AutoMigrate(&ReturningItem{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	if err := DB.Create(&ReturningItem{ID: "existing", Name: "old"}).Error; err != nil {
		t.Fatalf("seed failed: %v", err)
	}

	t.Run("wildcard RETURNING works", func(t *testing.T) {
		batch := []ReturningItem{
			{ID: "existing", Name: "conflict"},
			{ID: "new-wildcard", Name: "inserted"},
		}
		res := DB.Clauses(
			clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true},
			clause.Returning{},
		).Create(&batch)
		if res.Error != nil {
			t.Fatalf("unexpected error: %v", res.Error)
		}
		if res.RowsAffected != 1 {
			t.Errorf("expected RowsAffected=1, got %d", res.RowsAffected)
		}
		if len(batch) != 1 {
			t.Fatalf("expected 1 returned row, got %d: %+v", len(batch), batch)
		}
		if batch[0].ID != "new-wildcard" || batch[0].ServerTag != "from-db" {
			t.Errorf("unexpected returned row: %+v", batch[0])
		}
	})

	t.Run("explicit full-row RETURNING breaks ON CONFLICT DO NOTHING", func(t *testing.T) {
		batch := []ReturningItem{
			{ID: "existing", Name: "conflict"},
			{ID: "new-explicit", Name: "inserted"},
		}
		cols := []clause.Column{
			{Name: "id"},
			{Name: "name"},
			{Name: "server_tag"},
		}
		res := DB.Clauses(
			clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true},
			clause.Returning{Columns: cols},
		).Create(&batch)
		if res.Error != nil {
			t.Fatalf("unexpected error: %v", res.Error)
		}
		if res.RowsAffected != 1 {
			t.Errorf("expected RowsAffected=1, got %d", res.RowsAffected)
		}
		if len(batch) != 1 {
			t.Errorf("expected 1 returned row, got %d: %+v", len(batch), batch)
		} else if batch[0].ID != "new-explicit" || batch[0].ServerTag != "from-db" {
			t.Errorf("unexpected returned row: %+v", batch[0])
		}
		if len(batch) == 2 && batch[1].ServerTag != "from-db" {
			t.Errorf("inserted row was not even scanned in place: batch[1].ServerTag=%q, want %q", batch[1].ServerTag, "from-db")
		}
	})
}
