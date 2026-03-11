package common

import (
	"time"

	"github.com/google/uuid"
)

func NullableTimeToStr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

func NullableUUIDToStr(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}
