package driver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
)

// The pages of a SELECT, read with Offset on a real database, follow one
// another; a statement that cannot be wrapped is refused before it is sent.
func TestPages(t *testing.T) {
	both(t, func(t *testing.T, c connection.DBLogin) {
		for _, readOnly := range []bool{false, true} {
			c.ReadOnly = readOnly
			s := open(t, c)
			sql := "-- the numbers\n" + numbers(c, 25) + " ORDER BY g; -- done"
			var got []string
			offset := 0
			for page := 0; ; page++ {
				res, err := s.Query(context.Background(), sql, driver.QueryOptions{
					MaxRows: 10,
					Offset:  offset,
					OrderBy: 0,
					Desc:    false,
					Schema:  "",
				})
				if err != nil {
					t.Fatalf("read-only %v, page %d: %v", readOnly, page, err)
				}
				if !res.Wrappable || res.Offset != offset {
					t.Fatalf("read-only %v, page %d: %+v", readOnly, page, res)
				}
				for _, row := range res.Rows {
					got = append(got, *row[0])
				}
				offset += res.RowCount
				if !res.Truncated {
					break
				}
				if page > 3 {
					t.Fatal("too many pages")
				}
			}
			if len(got) != 25 || got[0] != "1" || got[10] != "11" || got[24] != "25" {
				t.Errorf("read-only %v: %v", readOnly, got)
			}
		}

		s := open(t, c)
		// A page after the last has no rows.
		res, err := s.Query(context.Background(), numbers(c, 3), driver.QueryOptions{
			Offset:  5,
			MaxRows: 0,
			OrderBy: 0,
			Desc:    false,
			Schema:  "",
		})
		if err != nil || res.RowCount != 0 || res.Truncated || len(res.Columns) != 1 {
			t.Errorf("after the last: %+v, %v", res, err)
		}
		show := "SHOW TIME ZONE"
		if c.Kind == connection.DBMySQL {
			show = "SHOW TABLES"
		}
		if res := query(t, s, show); res.Wrappable {
			t.Errorf("SHOW is wrappable: %+v", res)
		}
		if _, err := s.Query(context.Background(), show, driver.QueryOptions{
			Offset:  5,
			MaxRows: 0,
			OrderBy: 0,
			Desc:    false,
			Schema:  "",
		}); err == nil {
			t.Errorf("SHOW was paged")
		} else if e, ok := err.(*driver.Error); !ok || e.Kind != driver.KindQuery {
			t.Errorf("SHOW: %v", err)
		}
		if res := query(t, s, "SELECT 1 AS a, 2 AS b"); !res.Wrappable {
			t.Errorf("SELECT is not wrappable: %+v", res)
		}
		// Two columns of one name: PostgreSQL wraps it, MySQL would refuse.
		dup := query(t, s, "SELECT 1 AS a, 2 AS a")
		if dup.Wrappable != (c.Kind == connection.DBPostgres) {
			t.Errorf("two columns named a: wrappable %v", dup.Wrappable)
		}
		if dup.Wrappable {
			res, err := s.Query(context.Background(), "SELECT 1 AS a, 2 AS a UNION ALL SELECT 3, 4", driver.QueryOptions{
				Offset:  1,
				MaxRows: 0,
				OrderBy: 0,
				Desc:    false,
				Schema:  "",
			})
			if err != nil || fmt.Sprint(cells(res)) != "[[3 4]]" {
				t.Errorf("two columns named a, wrapped: %+v, %v", res, err)
			}
		}
	})
}
