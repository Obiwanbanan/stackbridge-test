package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"stackbridge/internal/core/helper"
	"stackbridge/internal/subscription/date"
	"stackbridge/internal/subscription/store"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

type Handler struct {
	repo *store.Repo
}

func NewHandler(repo *store.Repo) *Handler {
	return &Handler{repo: repo}
}

// Health godoc
// @Summary      Health check
// @Description  Returns service status
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /healthz [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	helper.RespondJSON(w, http.StatusOK, map[string]string{"status": "OK"})
}

// Create godoc
// @Summary      Create a subscription
// @Description  Create a new subscription record
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      SubscriptionRequest  true  "Subscription payload"
// @Success      201           {object}  SubscriptionResponse
// @Failure      400           {object}  helper.ErrorResponse
// @Failure      500           {object}  helper.ErrorResponse
// @Router       /subscriptions [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	sub, err := decodeSubscription(r)
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err = h.repo.Create(r.Context(), sub)
	if err != nil {
		slog.Error("create subscription", "err", err)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	slog.Info("subscription created", "id", sub.ID, "user_id", sub.UserID)
	helper.RespondJSON(w, http.StatusCreated, toResponse(sub))
}

// Get godoc
// @Summary      Get a subscription
// @Description  Get a single subscription by id
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "Subscription id"
// @Success      200  {object}  SubscriptionResponse
// @Failure      400  {object}  helper.ErrorResponse
// @Failure      404  {object}  helper.ErrorResponse
// @Failure      500  {object}  helper.ErrorResponse
// @Router       /subscriptions/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err := h.repo.GetByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		helper.RespondError(w, http.StatusNotFound, "subscription not found")
		return
	}
	if err != nil {
		slog.Error("get subscription", "err", err, "id", id)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	helper.RespondJSON(w, http.StatusOK, toResponse(sub))
}

// Update godoc
// @Summary      Update a subscription
// @Description  Replace an existing subscription by id
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id            path      int                  true  "Subscription id"
// @Param        subscription  body      SubscriptionRequest  true  "Subscription payload"
// @Success      200           {object}  SubscriptionResponse
// @Failure      400           {object}  helper.ErrorResponse
// @Failure      404           {object}  helper.ErrorResponse
// @Failure      500           {object}  helper.ErrorResponse
// @Router       /subscriptions/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	sub, err := decodeSubscription(r)
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	sub.ID = id

	updated, err := h.repo.Update(r.Context(), sub)
	if errors.Is(err, store.ErrNotFound) {
		helper.RespondError(w, http.StatusNotFound, "subscription not found")
		return
	}
	if err != nil {
		slog.Error("update subscription", "err", err, "id", id)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	slog.Info("subscription updated", "id", updated.ID)
	helper.RespondJSON(w, http.StatusOK, toResponse(updated))
}

// Delete godoc
// @Summary      Delete a subscription
// @Description  Delete a subscription by id
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      int  true  "Subscription id"
// @Success      204  "No Content"
// @Failure      400  {object}  helper.ErrorResponse
// @Failure      404  {object}  helper.ErrorResponse
// @Failure      500  {object}  helper.ErrorResponse
// @Router       /subscriptions/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		helper.RespondError(w, http.StatusNotFound, "subscription not found")
		return
	}
	if err != nil {
		slog.Error("delete subscription", "err", err, "id", id)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	slog.Info("subscription deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// List godoc
// @Summary      List subscriptions
// @Description  List subscriptions with optional filters
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name"
// @Param        limit         query     int     false  "Max records to return (default 50, max 100)"
// @Param        offset        query     int     false  "Records to skip (default 0)"
// @Success      200           {array}   SubscriptionResponse
// @Failure      400           {object}  helper.ErrorResponse
// @Failure      500           {object}  helper.ErrorResponse
// @Router       /subscriptions [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	userID, err := parseUserID(q.Get("user_id"))
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	filter := store.ListFilter{
		UserID:      userID,
		ServiceName: q.Get("service_name"),
		Limit:       parseLimit(q.Get("limit")),
		Offset:      parseOffset(q.Get("offset")),
	}

	subs, err := h.repo.List(r.Context(), filter)
	if err != nil {
		slog.Error("list subscriptions", "err", err)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	helper.RespondJSON(w, http.StatusOK, toResponseList(subs))
}

// Summary godoc
// @Summary      Sum subscriptions cost
// @Description  Total cost of subscriptions matching filters and active within the selected period
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       query     string  false  "Filter by user UUID"
// @Param        service_name  query     string  false  "Filter by service name"
// @Param        from          query     string  false  "Period start MM-YYYY"
// @Param        to            query     string  false  "Period end MM-YYYY"
// @Success      200           {object}  SummaryResponse
// @Failure      400           {object}  helper.ErrorResponse
// @Failure      500           {object}  helper.ErrorResponse
// @Router       /subscriptions/summary [get]
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	userID, err := parseUserID(q.Get("user_id"))
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	from, err := parsePeriod(q.Get("from"))
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, "from: "+err.Error())
		return
	}

	to, err := parsePeriod(q.Get("to"))
	if err != nil {
		helper.RespondError(w, http.StatusBadRequest, "to: "+err.Error())
		return
	}

	filter := store.SummaryFilter{
		UserID:      userID,
		ServiceName: q.Get("service_name"),
		From:        from,
		To:          to,
	}

	total, err := h.repo.Summary(r.Context(), filter)
	if err != nil {
		slog.Error("summary subscriptions", "err", err)
		helper.RespondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	helper.RespondJSON(w, http.StatusOK, SummaryResponse{TotalPrice: total})
}

func decodeSubscription(r *http.Request) (store.Subscription, error) {
	var req SubscriptionRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		return store.Subscription{}, errors.New("invalid JSON body")
	}
	return req.toModel()
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

func parseUserID(v string) (string, error) {
	if v == "" {
		return "", nil
	}
	if _, err := uuid.Parse(v); err != nil {
		return "", errors.New("user_id must be a valid UUID")
	}
	return v, nil
}

func parsePeriod(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	t, err := date.ParseMonthYear(v)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func parseLimit(v string) int {
	limit, err := strconv.Atoi(v)
	if err != nil || limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

func parseOffset(v string) int {
	offset, err := strconv.Atoi(v)
	if err != nil || offset < 0 {
		return 0
	}
	return offset
}
