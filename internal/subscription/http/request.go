package http

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	"stackbridge/internal/subscription/date"
	"stackbridge/internal/subscription/store"
)

type SubscriptionRequest struct {
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

type SubscriptionResponse struct {
	ID          int64  `json:"id" example:"1"`
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

type SummaryResponse struct {
	TotalPrice int64 `json:"total_price" example:"1200"`
}

func (req SubscriptionRequest) toModel() (store.Subscription, error) {
	if strings.TrimSpace(req.ServiceName) == "" {
		return store.Subscription{}, errors.New("service_name is required")
	}
	if req.Price < 0 {
		return store.Subscription{}, errors.New("price must be a non-negative integer")
	}
	if _, err := uuid.Parse(req.UserID); err != nil {
		return store.Subscription{}, errors.New("user_id must be a valid UUID")
	}

	startDate, err := date.ParseMonthYear(req.StartDate)
	if err != nil {
		return store.Subscription{}, errors.New("start_date: " + err.Error())
	}

	sub := store.Subscription{
		ServiceName: strings.TrimSpace(req.ServiceName),
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
	}

	if req.EndDate != "" {
		endDate, err := date.ParseMonthYear(req.EndDate)
		if err != nil {
			return store.Subscription{}, errors.New("end_date: " + err.Error())
		}
		if endDate.Before(startDate) {
			return store.Subscription{}, errors.New("end_date must not be earlier than start_date")
		}
		sub.EndDate = &endDate
	}

	return sub, nil
}

func toResponse(sub store.Subscription) SubscriptionResponse {
	resp := SubscriptionResponse{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserID:      sub.UserID,
		StartDate:   date.FormatMonthYear(sub.StartDate),
	}
	if sub.EndDate != nil {
		resp.EndDate = date.FormatMonthYear(*sub.EndDate)
	}
	return resp
}

func toResponseList(subs []store.Subscription) []SubscriptionResponse {
	out := make([]SubscriptionResponse, 0, len(subs))
	for _, sub := range subs {
		out = append(out, toResponse(sub))
	}
	return out
}
