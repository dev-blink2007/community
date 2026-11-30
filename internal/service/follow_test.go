package service

import (
	"context"
	"reflect"
	"testing"

	"community/internal/db"
	"community/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestFollowListPagination(t *testing.T) {
	service := &FollowService{}
	for _, tt := range []struct {
		name                string
		list                func(context.Context, uint, int, int) ([]model.User, int64, error)
		join, filter, order string
	}{
		{"followers", service.GetFollowers, "follower_id", "following_id", "follower_id"},
		{"followings", service.GetFollowings, "following_id", "follower_id", "following_id"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			testDB, err := gorm.Open(mysql.New(mysql.Config{
				SkipInitializeWithVersion: true,
			}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
			if err != nil {
				t.Fatal(err)
			}
			sqlDB, err := testDB.DB()
			if err != nil {
				t.Fatal(err)
			}
			oldDB := db.DB
			db.DB = testDB
			t.Cleanup(func() {
				db.DB = oldDB
				_ = sqlDB.Close()
			})

			type query struct {
				sql  string
				args []interface{}
			}
			var queries []query
			err = testDB.Callback().Query().After("gorm:query").Register("test:capture_follow_query", func(tx *gorm.DB) {
				queries = append(queries, query{tx.Statement.SQL.String(), tx.Statement.Vars})
				if total, ok := tx.Statement.Dest.(*int64); ok {
					*total = 12
					tx.RowsAffected = 1
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			users, total, err := tt.list(context.Background(), 7, 3, 6)
			if err != nil {
				t.Fatal(err)
			}
			if total != 12 || users == nil || len(users) != 0 {
				t.Fatalf("users = %v, total = %d; want empty initialized list and total 12", users, total)
			}

			from := " FROM `users` INNER JOIN follows ON users.id = follows." + tt.join + " WHERE follows." + tt.filter + " = ?"
			want := []query{
				{"SELECT count(*)" + from, []interface{}{uint(7)}},
				{"SELECT users.id, users.username, users.created_at, users.updated_at" + from +
					" ORDER BY follows." + tt.order + " ASC LIMIT ? OFFSET ?", []interface{}{uint(7), 3, 6}},
			}
			if !reflect.DeepEqual(queries, want) {
				t.Fatalf("queries = %#v; want %#v", queries, want)
			}
		})
	}
}
