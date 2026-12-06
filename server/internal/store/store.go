package store

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/go-sql-driver/mysql"

	"gear-checklist-api/internal/jscompat"
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

type DateTime struct {
	time.Time
}

func (t DateTime) MarshalJSON() ([]byte, error) {
	return []byte(`"` + t.UTC().Format(jscompat.TimeLayout) + `"`), nil
}

type Float float64

func (f Float) MarshalJSON() ([]byte, error) {
	if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
		return []byte("null"), nil
	}
	return []byte(jscompat.NumberToString(float64(f))), nil
}

func nullableFloat(f sql.NullFloat64) *Float {
	if !f.Valid {
		return nil
	}
	value := Float(f.Float64)
	return &value
}

func timeOf(t sql.NullTime) time.Time {
	return t.Time.Truncate(time.Millisecond)
}

func nullableTime(t sql.NullTime) *DateTime {
	if !t.Valid {
		return nil
	}
	return &DateTime{Time: timeOf(t)}
}

func now() time.Time {
	return jscompat.Truncate(time.Now())
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

const errDuplicateEntry = 1062

func isDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == errDuplicateEntry
}
