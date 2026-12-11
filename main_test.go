package main

import (
	"testing"

	"gorm.io/gorm"
	"gorm.io/playground/models"
)

// GORM_REPO: https://github.com/go-gorm/gorm.git
// GORM_BRANCH: master
// TEST_DRIVERS: mysql

// CVE-2026-142187: CreateView inlines the subquery vars with ExplainSQL, which does not escape backslashes.
// On MySQL a value ending in \' closes the literal early, so the rest of the value runs as SQL in the view.
func TestGORM(t *testing.T) {
	DB.Create(&[]models.User{{Name: "alice"}, {Name: "bob"}})

	payload := `\' OR 1=1 -- `
	query := DB.Model(&models.User{}).Select("id, name").Where("name = ?", payload)
	DB.Migrator().DropView("cve_users_view")
	if err := DB.Migrator().CreateView("cve_users_view", gorm.ViewOption{Query: query}); err != nil {
		t.Fatalf("CreateView: %v", err)
	}
	defer DB.Migrator().DropView("cve_users_view")

	var count int64
	if err := DB.Table("cve_users_view").Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Errorf("the view should only match name = %q and hold no rows, got %d rows: the value was injected as SQL", payload, count)
	}
}
