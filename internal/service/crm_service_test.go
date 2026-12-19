package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
)

func TestCalculateDiscount(t *testing.T) {
	tests := []struct {
		name     string
		base     int
		dType    string
		dVal     int
		wantDisc int
		wantFin  int
	}{
		{"none", 20000, "none", 500, 0, 20000},
		{"percent", 20000, "percent", 10, 2000, 18000},
		{"percent capped at 100", 20000, "percent", 150, 20000, 0},
		{"flat", 20000, "flat", 3500, 3500, 16500},
		{"flat capped at base", 20000, "flat", 25000, 20000, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			disc, fin := CalculateDiscount(tc.base, tc.dType, tc.dVal)
			if disc != tc.wantDisc || fin != tc.wantFin {
				t.Fatalf("got (%d, %d), want (%d, %d)", disc, fin, tc.wantDisc, tc.wantFin)
			}
		})
	}
}

func TestSubmitPublicLeadValidation(t *testing.T) {
	svc := NewCRMService(nil, nil)

	_, err := svc.SubmitPublicLead(context.Background(), PublicLeadInput{
		Source:   "package-modal",
		FullName: "Test User",
	})
	var valErr *domain.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for missing phone/email, got %v", err)
	}

	_, err = svc.SubmitPublicLead(context.Background(), PublicLeadInput{
		Source: "newsletter",
		Phone:  "9876543210",
	})
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for newsletter without email, got %v", err)
	}
}

func TestCreateBookingDateValidation(t *testing.T) {
	svc := NewCRMService(nil, nil)

	_, err := svc.CreateBooking(context.Background(), CreateBookingInput{
		LeadID:          uuid.New(),
		CustomerName:    "Aman",
		CustomerPhone:   "9876543210",
		TravelMode:      "Flight",
		TravelStartDate: "19-12-2026",
		TravelEndDate:   "2026-12-25",
		AdultsCount:     2,
		BaseAmount:      10000,
	})
	var valErr *domain.ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for bad start date format, got %v", err)
	}

	_, err = svc.CreateBooking(context.Background(), CreateBookingInput{
		LeadID:          uuid.New(),
		CustomerName:    "Aman",
		CustomerPhone:   "9876543210",
		TravelMode:      "Flight",
		TravelStartDate: "2026-12-25",
		TravelEndDate:   "2026-12-20",
		AdultsCount:     2,
		BaseAmount:      10000,
	})
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for endDate before startDate, got %v", err)
	}
}
