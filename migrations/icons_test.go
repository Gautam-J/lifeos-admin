package migrations_test

import (
	"context"
	"strings"
	"testing"

	"github.com/Gautam-J/lifeos-admin/internal/testdb"
	"github.com/Gautam-J/lifeos-admin/migrations"
)

// The names are as live: a leading emoji, and areas.emoji filled with it.
// ♟ and 🏍 carry U+FE0F, and 👨‍💻 is U+1F468 U+200D U+1F4BB.
func TestPlaceIconsFromEmoji(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 9); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`insert into areas (name, emoji) values ('⏳ Productivity', '⏳'), ('🏍️ Bike', '🏍️'), ('👨‍💻 Personal', '👨‍💻'),
			('🛒 Errands', '🛒'), ('Work', null), ('🛒', '🛒'), ('♟️ Chess', '♟️')`,
		`insert into projects (name) values ('📖 Reading Goal'), ('♟️ 1500 Elo')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.UpTo(ctx, db, 10); err != nil {
		t.Fatal(err)
	}
	for table, want := range map[string]string{
		"areas":    "Productivity=hourglass/yellow, Bike=motorbike/red, Personal=user/blue, Errands=-/-, Work=-/-, 🛒=-/-, Chess=crown/purple",
		"projects": "Reading Goal=book-open/orange, 1500 Elo=crown/purple",
	} {
		var got string
		q := `select string_agg(name || '=' || coalesce(icon, '-') || '/' || coalesce(icon_color, '-'), ', ' order by id) from ` + table
		if err := db.QueryRow(q).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s:\n got %s\nwant %s", table, got, want)
		}
	}
	var n int
	if err := db.QueryRow(`select count(*) from information_schema.columns where table_name = 'areas' and column_name = 'emoji'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("areas.emoji columns after Up = %d, %v; want 0", n, err)
	}
}

func TestPlaceIconChecks(t *testing.T) {
	admin, _ := testdb.NewAdmin(t)
	ctx := context.Background()
	for _, table := range []string{"areas", "projects"} {
		mustExec(t, admin, `insert into `+table+` (name) values ('x')`)
		mustExec(t, admin, `update `+table+` set icon = 'house', icon_color = 'grey'`)
		for _, set := range []string{"icon_color = 'pink'", "icon = 'Bad Name'", "icon = ''", "icon = '" + strings.Repeat("a", 41) + "'"} {
			if _, err := admin.Exec(ctx, `update `+table+` set `+set); err == nil || !strings.Contains(err.Error(), "violates check constraint") {
				t.Errorf("%s set %.20s: %v, want a check violation", table, set, err)
			}
		}
	}
}

func TestPlaceIconsDown(t *testing.T) {
	db := testdb.Baseline(t)
	ctx := context.Background()
	if err := migrations.UpTo(ctx, db, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`insert into areas (name, icon, icon_color) values ('Bike', 'motorbike', 'red')`); err != nil {
		t.Fatal(err)
	}
	if err := migrations.DownTo(ctx, db, 9); err != nil {
		t.Fatal(err)
	}
	var cols string
	if err := db.QueryRow(`select string_agg(table_name || '.' || column_name, ',' order by 1) from information_schema.columns
		where table_schema = 'public' and column_name in ('emoji', 'icon', 'icon_color')`).Scan(&cols); err != nil {
		t.Fatal(err)
	}
	if cols != "areas.emoji" {
		t.Errorf("columns after Down = %q, want areas.emoji", cols)
	}
	var name string
	var emoji *string
	if err := db.QueryRow(`select name, emoji from areas`).Scan(&name, &emoji); err != nil || name != "Bike" || emoji != nil {
		t.Errorf("area after Down = %q, %v, %v; want Bike, nil", name, emoji, err)
	}
}
