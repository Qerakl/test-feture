package recurrence

import (
	"encoding/json"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Kind string

const (
	KindDaily         Kind = "daily"
	KindMonthly       Kind = "monthly"
	KindSpecificDates Kind = "specific_dates"
	KindDayParity     Kind = "day_parity"
)

func (k Kind) Valid() bool {
	switch k {
	case KindDaily, KindMonthly, KindSpecificDates, KindDayParity:
		return true
	default:
		return false
	}
}

type Rule struct {
	ID             int64           `json:"id"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	DefaultStatus  taskdomain.Status `json:"default_status"`
	Kind           Kind            `json:"kind"`
	Config         json.RawMessage `json:"config"`
	AnchorAt       time.Time       `json:"anchor_at"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
