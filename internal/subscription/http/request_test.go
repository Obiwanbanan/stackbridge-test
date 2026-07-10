package http

import "testing"

const validUUID = "60601fee-2bf1-4721-ae6f-7636e79a0cba"

func TestToModelValid(t *testing.T) {
	req := SubscriptionRequest{
		ServiceName: "  Yandex Plus  ",
		Price:       400,
		UserID:      validUUID,
		StartDate:   "07-2025",
		EndDate:     "12-2025",
	}

	sub, err := req.toModel()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.ServiceName != "Yandex Plus" {
		t.Errorf("service_name not trimmed: %q", sub.ServiceName)
	}
	if sub.Price != 400 || sub.UserID != validUUID {
		t.Errorf("unexpected mapping: %+v", sub)
	}
	if sub.StartDate.Year() != 2025 || sub.StartDate.Month() != 7 {
		t.Errorf("start_date not mapped: %v", sub.StartDate)
	}
	if sub.EndDate == nil || sub.EndDate.Month() != 12 {
		t.Errorf("end_date not mapped: %v", sub.EndDate)
	}
}

func TestToModelNoEndDate(t *testing.T) {
	req := SubscriptionRequest{ServiceName: "Netflix", Price: 0, UserID: validUUID, StartDate: "01-2025"}
	sub, err := req.toModel()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.EndDate != nil {
		t.Errorf("expected nil end_date, got %v", sub.EndDate)
	}
}

func TestToModelInvalid(t *testing.T) {
	tests := []struct {
		name string
		req  SubscriptionRequest
	}{
		{"empty service_name", SubscriptionRequest{ServiceName: "  ", Price: 1, UserID: validUUID, StartDate: "07-2025"}},
		{"negative price", SubscriptionRequest{ServiceName: "X", Price: -1, UserID: validUUID, StartDate: "07-2025"}},
		{"bad uuid", SubscriptionRequest{ServiceName: "X", Price: 1, UserID: "not-a-uuid", StartDate: "07-2025"}},
		{"missing start_date", SubscriptionRequest{ServiceName: "X", Price: 1, UserID: validUUID, StartDate: ""}},
		{"bad start_date", SubscriptionRequest{ServiceName: "X", Price: 1, UserID: validUUID, StartDate: "2025-07"}},
		{"bad end_date", SubscriptionRequest{ServiceName: "X", Price: 1, UserID: validUUID, StartDate: "07-2025", EndDate: "bad"}},
		{"end before start", SubscriptionRequest{ServiceName: "X", Price: 1, UserID: validUUID, StartDate: "05-2025", EndDate: "01-2025"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.req.toModel(); err == nil {
				t.Fatalf("expected error, got none")
			}
		})
	}
}
