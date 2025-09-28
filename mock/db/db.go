package db

import (
	"database/sql/driver"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func NewMockDB() (sqlmock.Sqlmock, error) {
	_, mock, err := sqlmock.New()
	if err != nil {
		return nil, err
	}

	return mock, nil
}

type AnyTime struct{}

func (a AnyTime) Match(v driver.Value) bool {
	_, ok := v.(time.Time)
	return ok
}
