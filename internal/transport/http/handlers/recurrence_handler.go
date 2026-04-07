package handlers

import (
	"errors"
	"net/http"
	"time"

	taskusecase "example.com/taskservice/internal/usecase/task"
)

type RecurrenceHandler struct {
	usecase taskusecase.Usecase
}

func NewRecurrenceHandler(usecase taskusecase.Usecase) *RecurrenceHandler {
	return &RecurrenceHandler{usecase: usecase}
}

func (h *RecurrenceHandler) List(w http.ResponseWriter, r *http.Request) {
	rules, err := h.usecase.ListRecurrenceRules(r.Context())
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	out := make([]recurrenceRuleDTO, 0, len(rules))
	for i := range rules {
		out = append(out, newRecurrenceRuleDTO(&rules[i]))
	}

	writeJSON(w, http.StatusOK, out)
}

type materializeRequest struct {
	Until string `json:"until"`
}

func (h *RecurrenceHandler) Materialize(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var req materializeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if req.Until == "" {
		writeError(w, http.StatusBadRequest, errors.New("until is required (YYYY-MM-DD)"))
		return
	}

	until, err := time.ParseInLocation("2006-01-02", req.Until, time.UTC)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	tasks, err := h.usecase.MaterializeRecurrenceRule(r.Context(), id, until)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}

	out := make([]taskDTO, 0, len(tasks))
	for i := range tasks {
		out = append(out, newTaskDTO(&tasks[i]))
	}

	writeJSON(w, http.StatusOK, struct {
		Created int       `json:"created"`
		Tasks   []taskDTO `json:"tasks"`
	}{
		Created: len(out),
		Tasks:   out,
	})
}
