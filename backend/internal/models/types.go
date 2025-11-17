package models

import (
	"database/sql/driver"

	"github.com/lib/pq"
)

// StringArray provides proper driver support for Postgres text[] columns.
type StringArray []string

// Value implements driver.Valuer for storing the slice as text[].
func (a StringArray) Value() (driver.Value, error) {
	return pq.StringArray(a).Value()
}

// Scan implements sql.Scanner for reading text[] columns.
func (a *StringArray) Scan(value interface{}) error {
	return (*pq.StringArray)(a).Scan(value)
}
