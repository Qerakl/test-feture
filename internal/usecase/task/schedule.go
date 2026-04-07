package task

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
)

const defaultMaterializationDays = 90

type dailyConfig struct {
	EveryNDays int `json:"every_n_days"`
}

type monthlyConfig struct {
	DayOfMonth int `json:"day_of_month"`
}

type specificDatesConfig struct {
	Dates []string `json:"dates"`
}

type dayParityConfig struct {
	Parity string `json:"parity"`
}

func occurrencesInRange(kind recurrencedomain.Kind, configJSON []byte, anchor, rangeEnd time.Time) ([]time.Time, error) {
	if rangeEnd.Before(anchor) {
		return nil, nil
	}

	anchor = anchor.UTC()
	rangeEnd = rangeEnd.UTC()

	switch kind {
	case recurrencedomain.KindDaily:
		var cfg dailyConfig
		if err := json.Unmarshal(configJSON, &cfg); err != nil {
			return nil, fmt.Errorf("%w: daily config: %v", recurrencedomain.ErrInvalidRecurrence, err)
		}
		if cfg.EveryNDays < 1 {
			return nil, fmt.Errorf("%w: every_n_days must be >= 1", recurrencedomain.ErrInvalidRecurrence)
		}
		return dailyEveryNDays(anchor, rangeEnd, cfg.EveryNDays), nil

	case recurrencedomain.KindMonthly:
		var cfg monthlyConfig
		if err := json.Unmarshal(configJSON, &cfg); err != nil {
			return nil, fmt.Errorf("%w: monthly config: %v", recurrencedomain.ErrInvalidRecurrence, err)
		}
		if cfg.DayOfMonth < 1 || cfg.DayOfMonth > 30 {
			return nil, fmt.Errorf("%w: day_of_month must be 1..30", recurrencedomain.ErrInvalidRecurrence)
		}
		return monthlyOnDay(anchor, rangeEnd, cfg.DayOfMonth), nil

	case recurrencedomain.KindSpecificDates:
		var cfg specificDatesConfig
		if err := json.Unmarshal(configJSON, &cfg); err != nil {
			return nil, fmt.Errorf("%w: specific_dates config: %v", recurrencedomain.ErrInvalidRecurrence, err)
		}
		if len(cfg.Dates) == 0 {
			return nil, fmt.Errorf("%w: dates must not be empty", recurrencedomain.ErrInvalidRecurrence)
		}
		return specificDates(anchor, rangeEnd, cfg.Dates)

	case recurrencedomain.KindDayParity:
		var cfg dayParityConfig
		if err := json.Unmarshal(configJSON, &cfg); err != nil {
			return nil, fmt.Errorf("%w: day_parity config: %v", recurrencedomain.ErrInvalidRecurrence, err)
		}
		even := cfg.Parity == "even"
		odd := cfg.Parity == "odd"
		if !even && !odd {
			return nil, fmt.Errorf("%w: parity must be even or odd", recurrencedomain.ErrInvalidRecurrence)
		}
		return dayParity(anchor, rangeEnd, even), nil

	default:
		return nil, fmt.Errorf("%w: unknown kind", recurrencedomain.ErrInvalidRecurrence)
	}
}

func truncateToUTCDate(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func combineDateWithAnchorClock(day time.Time, anchor time.Time) time.Time {
	a := anchor.UTC()
	d := day.UTC()
	return time.Date(d.Year(), d.Month(), d.Day(), a.Hour(), a.Minute(), a.Second(), a.Nanosecond(), time.UTC)
}

func dailyEveryNDays(anchor, rangeEnd time.Time, every int) []time.Time {
	anchorDay := truncateToUTCDate(anchor)
	endDay := truncateToUTCDate(rangeEnd)
	out := make([]time.Time, 0)
	for i := 0; ; i++ {
		d := anchorDay.AddDate(0, 0, i*every)
		if d.After(endDay) {
			break
		}
		out = append(out, combineDateWithAnchorClock(d, anchor))
	}
	return out
}

func monthlyOnDay(anchor, rangeEnd time.Time, dom int) []time.Time {
	anchorDay := truncateToUTCDate(anchor)
	endDay := truncateToUTCDate(rangeEnd)
	y, m, _ := anchorDay.Date()
	out := make([]time.Time, 0)

	for {
		monthStart := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
		if monthStart.After(endDay) {
			break
		}

		candidate := time.Date(y, m, dom, 0, 0, 0, 0, time.UTC)
		if candidate.Month() == m && candidate.Day() == dom {
			cd := truncateToUTCDate(candidate)
			if !cd.Before(anchorDay) && !cd.After(endDay) {
				out = append(out, combineDateWithAnchorClock(candidate, anchor))
			}
		}

		if m == time.December {
			y++
			m = time.January
		} else {
			m++
		}
	}
	return out
}

func specificDates(anchor, rangeEnd time.Time, dates []string) ([]time.Time, error) {
	anchorDay := truncateToUTCDate(anchor)
	endDay := truncateToUTCDate(rangeEnd)
	parsed := make([]time.Time, 0, len(dates))
	seen := make(map[string]struct{})
	for _, s := range dates {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		t, err := time.ParseInLocation("2006-01-02", s, time.UTC)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid date %q", recurrencedomain.ErrInvalidRecurrence, s)
		}
		parsed = append(parsed, t)
	}
	sort.Slice(parsed, func(i, j int) bool { return parsed[i].Before(parsed[j]) })

	out := make([]time.Time, 0)
	for _, day := range parsed {
		d := truncateToUTCDate(day)
		if d.Before(anchorDay) || d.After(endDay) {
			continue
		}
		out = append(out, combineDateWithAnchorClock(d, anchor))
	}
	return out, nil
}

func dayParity(anchor, rangeEnd time.Time, even bool) []time.Time {
	anchorDay := truncateToUTCDate(anchor)
	endDay := truncateToUTCDate(rangeEnd)
	out := make([]time.Time, 0)
	for d := anchorDay; !d.After(endDay); d = d.AddDate(0, 0, 1) {
		day := d.Day()
		isEven := day%2 == 0
		if isEven == even {
			out = append(out, combineDateWithAnchorClock(d, anchor))
		}
	}
	return out
}
