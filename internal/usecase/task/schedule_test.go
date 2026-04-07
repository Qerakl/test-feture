package task

import (
	"testing"
	"time"

	recurrencedomain "example.com/taskservice/internal/domain/recurrence"
)

func TestDailyEveryNDays(t *testing.T) {
	anchor := time.Date(2026, 4, 7, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	cfg := []byte(`{"every_n_days":2}`)
	got, err := occurrencesInRange(recurrencedomain.KindDaily, cfg, anchor, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 7 {
		t.Fatalf("expected 7 occurrences, got %d", len(got))
	}
	if got[0] != anchor {
		t.Fatalf("first: %v", got[0])
	}
	if got[1].Day() != 9 {
		t.Fatalf("second day: %v", got[1])
	}
}

func TestMonthlySkipsInvalidDay(t *testing.T) {
	anchor := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	end := time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC)
	cfg := []byte(`{"day_of_month":30}`)
	got, err := occurrencesInRange(recurrencedomain.KindMonthly, cfg, anchor, end)
	if err != nil {
		t.Fatal(err)
	}
	// Jan 30, Mar 30 (Feb has no 30)
	var feb bool
	for _, ts := range got {
		if ts.Month() == time.February {
			feb = true
		}
	}
	if feb {
		t.Fatal("February should be skipped for day 30")
	}
}

func TestDayParityEven(t *testing.T) {
	anchor := time.Date(2026, 4, 1, 8, 30, 0, 0, time.UTC)
	end := time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC)
	cfg := []byte(`{"parity":"even"}`)
	got, err := occurrencesInRange(recurrencedomain.KindDayParity, cfg, anchor, end)
	if err != nil {
		t.Fatal(err)
	}
	for _, ts := range got {
		if ts.Day()%2 != 0 {
			t.Fatalf("expected even day, got %v", ts)
		}
	}
}

func TestSpecificDates(t *testing.T) {
	anchor := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	cfg := []byte(`{"dates":["2026-04-10","2026-04-02","2026-05-01"]}`)
	got, err := occurrencesInRange(recurrencedomain.KindSpecificDates, cfg, anchor, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3, got %d", len(got))
	}
}
