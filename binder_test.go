package orm

import (
	"database/sql"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

type User struct {
	ID   int64
	Name string
	Timestamps
}

func (u User) ConfigureEntity(e *EntityConfigurator) {
	e.Table("users")
}

type Address struct {
	ID   int
	Path string
}

func TestBind(t *testing.T) {
	t.Run("single result", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoError(t, err)
		mock.
			ExpectQuery("SELECT .* FROM users").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at", "deleted_at"}).
				AddRow(1, "amirreza", sql.NullTime{Time: time.Now(), Valid: true}, sql.NullTime{Time: time.Now(), Valid: true}, sql.NullTime{}))
		rows, err := db.Query(`SELECT * FROM users`)
		assert.NoError(t, err)

		u := &User{}
		md := schemaOfHeavyReflectionStuff(u)
		err = newBinder(md).bind(rows, u)
		assert.NoError(t, err)

		assert.Equal(t, "amirreza", u.Name)
	})

	t.Run("multi result", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		assert.NoError(t, err)
		mock.
			ExpectQuery("SELECT .* FROM users").
			WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(1, "amirreza").AddRow(2, "milad"))

		rows, err := db.Query(`SELECT * FROM users`)
		assert.NoError(t, err)

		md := schemaOfHeavyReflectionStuff(&User{})
		var users []*User
		err = newBinder(md).bind(rows, &users)
		assert.NoError(t, err)

		assert.Equal(t, "amirreza", users[0].Name)
		assert.Equal(t, "milad", users[1].Name)
	})
}

func TestBindMap(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	mock.
		ExpectQuery("SELECT .* FROM users").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at", "deleted_at"}).
			AddRow(1, "amirreza", sql.NullTime{Time: time.Now(), Valid: true}, sql.NullTime{Time: time.Now(), Valid: true}, sql.NullTime{}))
	rows, err := db.Query(`SELECT * FROM users`)
	assert.NoError(t, err)

	ms, err := bindToMap(rows)

	assert.NoError(t, err)
	assert.NotEmpty(t, ms)

	assert.Len(t, ms, 1)
}

type timedEvent struct {
	ID       int64
	StartsAt time.Time
	EndsAt   *time.Time
}

func (timedEvent) ConfigureEntity(e *EntityConfigurator) {
	e.Table("events")
}

func TestBindTimeFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Date(2023, 10, 4, 12, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	mock.ExpectQuery("SELECT .* FROM events").WillReturnRows(
		sqlmock.NewRows([]string{"id", "starts_at", "ends_at"}).
			AddRow(1, start, nil).
			AddRow(2, start, end))
	rows, err := db.Query("SELECT * FROM events")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	md := schemaOfHeavyReflectionStuff(&timedEvent{})
	var events []timedEvent
	if err := newBinder(md).bind(rows, &events); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, []timedEvent{{1, start, nil}, {2, start, &end}}, events)
	assert.Len(t, md.fields, 3)
	assert.Equal(t, []interface{}{start}, valuesOfField(reflect.ValueOf(start)))
	assert.Equal(t, []interface{}{&end}, valuesOfField(reflect.ValueOf(&end)))
	assert.Len(t, pointersOf(reflect.ValueOf(&timedEvent{})), 3)
}
