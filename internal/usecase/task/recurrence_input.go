package task

import (
	"encoding/json"
	"fmt"
	"strings"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
)

type RecurrenceInput struct {
	Kind         string   `json:"kind"`
	EveryNDays   int      `json:"every_n_days"`
	DayOfMonth   int      `json:"day_of_month"`
	Dates        []string `json:"dates"`
	Parity       string   `json:"parity"`
}

func recurrenceConfigFromInput(in *RecurrenceInput) (recurrencedomain.Kind, []byte, error) {
	if in == nil {
		return "", nil, fmt.Errorf("%w: recurrence is nil", recurrencedomain.ErrInvalidRecurrence)
	}

	kind := recurrencedomain.Kind(strings.TrimSpace(in.Kind))
	if !kind.Valid() {
		return "", nil, fmt.Errorf("%w: invalid kind", recurrencedomain.ErrInvalidRecurrence)
	}

	switch kind {
	case recurrencedomain.KindDaily:
		n := in.EveryNDays
		if n < 1 {
			n = 1
		}
		raw, err := json.Marshal(dailyConfig{EveryNDays: n})
		if err != nil {
			return "", nil, err
		}
		return kind, raw, nil

	case recurrencedomain.KindMonthly:
		if in.DayOfMonth < 1 || in.DayOfMonth > 30 {
			return "", nil, fmt.Errorf("%w: day_of_month must be 1..30", recurrencedomain.ErrInvalidRecurrence)
		}
		raw, err := json.Marshal(monthlyConfig{DayOfMonth: in.DayOfMonth})
		if err != nil {
			return "", nil, err
		}
		return kind, raw, nil

	case recurrencedomain.KindSpecificDates:
		if len(in.Dates) == 0 {
			return "", nil, fmt.Errorf("%w: dates must not be empty", recurrencedomain.ErrInvalidRecurrence)
		}
		raw, err := json.Marshal(specificDatesConfig{Dates: in.Dates})
		if err != nil {
			return "", nil, err
		}
		return kind, raw, nil

	case recurrencedomain.KindDayParity:
		p := strings.TrimSpace(strings.ToLower(in.Parity))
		if p != "even" && p != "odd" {
			return "", nil, fmt.Errorf("%w: parity must be even or odd", recurrencedomain.ErrInvalidRecurrence)
		}
		raw, err := json.Marshal(dayParityConfig{Parity: p})
		if err != nil {
			return "", nil, err
		}
		return kind, raw, nil

	default:
		return "", nil, fmt.Errorf("%w: unknown kind", recurrencedomain.ErrInvalidRecurrence)
	}
}
