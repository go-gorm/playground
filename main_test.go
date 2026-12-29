package main

import (
	"database/sql"
	"regexp"
	"strconv"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/playground/models"
)

// GORM_REPO: https://github.com/go-gorm/gorm.git
// GORM_BRANCH: master
// TEST_DRIVERS: sqlite, mysql, postgres, sqlserver

func TestGORM(t *testing.T) {
	user := models.User{Name: "jinzhu"}

	DB.Create(&user)

	var result models.User
	if err := DB.First(&result, user.ID).Error; err != nil {
		t.Errorf("Failed, got error: %v", err)
	}
}

// Reproduces https://github.com/go-gorm/gorm/issues/7968
//
// Association.buildCondition renders JoinTable.QueryClauses with a temporary
// Statement (which uses numbered $N placeholders on PostgreSQL) and injects the
// rendered SQL plus Vars into the outer Statement as a raw clause.Expr without
// renumbering $N. The outer Statement already has $1 for the user_id join
// condition, so the resulting query reuses $1 and leaves an unreferenced $2:
//
//	SELECT "issue7968_roles"."id", ... FROM "issue7968_roles"
//	JOIN "issue7968_user_roles" ON ... AND "issue7968_user_roles"."user_id" = $1
//	WHERE "issue7968_user_roles"."tenant_id" = $1
//	-- Vars: [u-1 tenant-a]
//
// PostgreSQL rejects this with SQLSTATE 42P18 (could not determine data type of
// parameter $2). DryRun + a postgres dialector avoids needing a live PG server
// while still producing the exact SQL and Vars sent to pgx.
type issue7968User struct {
	ID    string          `gorm:"primaryKey"`
	Roles []issue7968Role `gorm:"many2many:issue7968_user_roles"`
}

type issue7968Role struct {
	ID       string `gorm:"primaryKey"`
	TenantID string
}

type issue7968UserRole struct {
	TenantID        string `gorm:"primaryKey"`
	Issue7968UserID string `gorm:"primaryKey"`
	Issue7968RoleID string `gorm:"primaryKey"`
}

func TestAssociationJoinTableQueryClausesNumberedPlaceholders(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: &sql.DB{}}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SetupJoinTable(&issue7968User{}, "Roles", &issue7968UserRole{}); err != nil {
		t.Fatal(err)
	}

	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(&issue7968User{}); err != nil {
		t.Fatal(err)
	}
	tenantClause := clause.Where{
		Exprs: []clause.Expression{
			clause.Eq{Column: clause.Column{Table: "issue7968_user_roles", Name: "tenant_id"}, Value: "tenant-a"},
		},
	}
	rel := stmt.Schema.Relationships.Relations["Roles"]
	rel.JoinTable.QueryClauses = append(rel.JoinTable.QueryClauses, tenantClause)
	rel.FieldSchema.QueryClauses = append(rel.FieldSchema.QueryClauses, clause.Where{
		Exprs: []clause.Expression{
			clause.Eq{Column: clause.Column{Table: "issue7968_roles", Name: "tenant_id"}, Value: "tenant-a"},
		},
	})

	var capturedSQL string
	var capturedVars []interface{}
	db.Callback().Query().After("gorm:query").Register("capture:issue7968", func(tx *gorm.DB) {
		capturedSQL = tx.Statement.SQL.String()
		capturedVars = append([]interface{}{}, tx.Statement.Vars...)
	})

	var roles []issue7968Role
	if err := db.Model(&issue7968User{ID: "u-1"}).Association("Roles").Find(&roles); err != nil {
		t.Fatal(err)
	}

	matches := regexp.MustCompile(`\$(\d+)`).FindAllStringSubmatch(capturedSQL, -1)
	seen := make(map[int]int)
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}
		seen[n]++
	}
	t.Logf("SQL : %s", capturedSQL)
	t.Logf("VARS: %v", capturedVars)

	for n := 1; n <= len(capturedVars); n++ {
		if seen[n] != 1 {
			t.Errorf("placeholder $%d appears %d times, expected exactly 1 (numbered placeholders must be renumbered when merging JoinTable QueryClauses)", n, seen[n])
		}
	}
	for n := range seen {
		if n > len(capturedVars) {
			t.Errorf("SQL references $%d but only %d vars are bound", n, len(capturedVars))
		}
	}
}

// func TestGORMGen(t *testing.T) {
// 	user := models.User{Name: "jinzhu2"}
// 	ctx := context.Background()
//
// 	gorm.G[models.User](DB).Create(ctx, &user)
//
// 	if u, err := gorm.G[models.User](DB).Where(g.User.ID.Eq(user.ID)).First(ctx); err != nil {
// 		t.Errorf("Failed, got error: %v", err)
// 	} else if u.Name != user.Name {
// 		t.Errorf("Failed, got user name: %v", u.Name)
// 	}
// }
