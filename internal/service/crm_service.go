package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
	"github.com/pkmrr2011/tripyaan-backend/internal/repository"
)

type CRMService struct {
	crm     *repository.CRMRepo
	catalog *repository.CatalogRepo
}

func NewCRMService(crm *repository.CRMRepo, catalog *repository.CatalogRepo) *CRMService {
	return &CRMService{crm: crm, catalog: catalog}
}

type PublicLeadInput struct {
	Source             string          `json:"source" binding:"required,oneof=package-modal customize-wizard build-trip-form query-page newsletter"`
	FullName           string          `json:"fullName" binding:"max=180"`
	Phone              string          `json:"phone" binding:"max=40"`
	Email              string          `json:"email" binding:"omitempty,email,max=255"`
	Message            string          `json:"message" binding:"max=3000"`
	Destination        string          `json:"destination" binding:"max=150"`
	Budget             string          `json:"budget" binding:"max=120"`
	PackageID          *uuid.UUID      `json:"packageId"`
	Details            json.RawMessage `json:"details"`
	CreateCustomPkg    bool            `json:"createCustomPackage"`
	CustomTitle        string          `json:"customTitle" binding:"max=255"`
	CoverMediaID       *uuid.UUID      `json:"coverMediaId"`
	Travellers         string          `json:"travellers" binding:"max=120"`
	TravelDates        string          `json:"travelDates" binding:"max=150"`
	JourneyPreferences json.RawMessage `json:"journeyPreferences"`
}

type PublicLeadResult struct {
	Lead          *domain.Lead          `json:"lead"`
	CustomPackage *domain.CustomPackage `json:"customPackage,omitempty"`
}

func validateLeadContact(source, phone, email string) error {
	p := strings.TrimSpace(phone)
	e := strings.TrimSpace(email)
	if source == "newsletter" && e == "" {
		return domain.NewValidationError("email is required for newsletter")
	}
	if p == "" && e == "" {
		return domain.NewValidationError("at least phone or email is required")
	}
	return nil
}

func (s *CRMService) SubmitPublicLead(ctx context.Context, in PublicLeadInput) (*PublicLeadResult, error) {
	if err := validateLeadContact(in.Source, in.Phone, in.Email); err != nil {
		return nil, err
	}
	if len(in.Details) == 0 {
		in.Details = json.RawMessage(`[]`)
	}
	leadInput := &domain.Lead{
		Source:      in.Source,
		Status:      "new",
		Priority:    "warm",
		IsRead:      false,
		FullName:    in.FullName,
		Phone:       in.Phone,
		Email:       in.Email,
		Message:     in.Message,
		Destination: in.Destination,
		Budget:      in.Budget,
		PackageID:   in.PackageID,
		Details:     in.Details,
	}

	if !in.CreateCustomPkg {
		lead, err := s.crm.CreateLead(ctx, leadInput)
		if err != nil {
			return nil, err
		}
		return &PublicLeadResult{Lead: lead}, nil
	}

	tok, err := auth.GenerateAccessToken32()
	if err != nil {
		return nil, err
	}
	if len(in.JourneyPreferences) == 0 {
		in.JourneyPreferences = json.RawMessage(`{}`)
	}
	title := in.CustomTitle
	if title == "" {
		title = "Custom Trip — " + in.Destination
	}
	cpInput := &domain.CustomPackage{
		Code:               fmt.Sprintf("CP-%d-%s", time.Now().UTC().Year(), uuid.NewString()[:6]),
		AccessToken:        tok,
		BasePackageID:      in.PackageID,
		CreatedByType:      "user",
		Status:             "submitted",
		Title:              title,
		Destination:        in.Destination,
		CoverMediaID:       in.CoverMediaID,
		Gallery:            json.RawMessage(`[]`),
		Travellers:         in.Travellers,
		TravelDates:        in.TravelDates,
		JourneyPreferences: in.JourneyPreferences,
		PackageData:        json.RawMessage(`{}`),
	}
	lead, cp, err := s.crm.CreateLeadWithCustomPackage(ctx, leadInput, cpInput)
	if err != nil {
		return nil, err
	}
	return &PublicLeadResult{Lead: lead, CustomPackage: cp}, nil
}

type CreateBookingInput struct {
	LeadID          uuid.UUID       `json:"leadId" binding:"required"`
	PackageID       *uuid.UUID      `json:"packageId"`
	CustomPackageID *uuid.UUID      `json:"customPackageId"`
	CustomerName    string          `json:"customerName" binding:"required,max=180"`
	CustomerPhone   string          `json:"customerPhone" binding:"required,max=40"`
	CustomerEmail   string          `json:"customerEmail" binding:"omitempty,email,max=255"`
	TravelMode      string          `json:"travelMode" binding:"required,oneof=Flight Train Bus Cab"`
	TravelStartDate string          `json:"travelStartDate" binding:"required"`
	TravelEndDate   string          `json:"travelEndDate" binding:"required"`
	AdultsCount     int16           `json:"adultsCount" binding:"required,min=1"`
	ChildrenCount   int16           `json:"childrenCount" binding:"min=0"`
	TravellerDetails json.RawMessage `json:"travellerDetails"`
	BaseAmount      int             `json:"baseAmount" binding:"required,min=0"`
	DiscountType    string          `json:"discountType" binding:"omitempty,oneof=none percent flat"`
	DiscountValue   int             `json:"discountValue" binding:"min=0"`
	DiscountCode    string          `json:"discountCode" binding:"max=50"`
	DiscountReason  string          `json:"discountReason" binding:"max=180"`
	SpecialRequests string          `json:"specialRequests" binding:"max=2000"`
	AssignedTo      *uuid.UUID      `json:"assignedTo"`
}

func CalculateDiscount(base int, dType string, dVal int) (discountAmt, finalAmt int) {
	switch dType {
	case "percent":
		if dVal > 100 {
			dVal = 100
		}
		discountAmt = (base * dVal) / 100
	case "flat":
		discountAmt = dVal
	default:
		discountAmt = 0
	}
	if discountAmt > base {
		discountAmt = base
	}
	return discountAmt, base - discountAmt
}

func (s *CRMService) CreateBooking(ctx context.Context, in CreateBookingInput) (*domain.Booking, error) {
	startDt, err := time.Parse("2006-01-02", in.TravelStartDate)
	if err != nil {
		return nil, domain.NewValidationError("travelStartDate must be YYYY-MM-DD")
	}
	endDt, err := time.Parse("2006-01-02", in.TravelEndDate)
	if err != nil {
		return nil, domain.NewValidationError("travelEndDate must be YYYY-MM-DD")
	}
	if endDt.Before(startDt) {
		return nil, domain.NewValidationError("travelEndDate cannot be before travelStartDate")
	}

	dType := in.DiscountType
	if dType == "" {
		dType = "none"
	}
	discountAmt, finalAmt := CalculateDiscount(in.BaseAmount, dType, in.DiscountValue)

	var snapshot any = map[string]any{"source": "manual"}
	if in.CustomPackageID != nil {
		cp, err := s.crm.GetCustomPackageByID(ctx, *in.CustomPackageID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, domain.NewValidationError("referenced customPackageId does not exist")
			}
			return nil, err
		}
		snapshot = cp
	} else if in.PackageID != nil {
		pkg, err := s.catalog.GetPackageByID(ctx, *in.PackageID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, domain.NewValidationError("referenced packageId does not exist")
			}
			return nil, err
		}
		snapshot = pkg
	}
	snapBytes, _ := json.Marshal(snapshot)
	if len(in.TravellerDetails) == 0 {
		in.TravellerDetails = json.RawMessage(`[]`)
	}

	return s.crm.CreateBooking(ctx, &domain.Booking{
		BookingRef:       fmt.Sprintf("TY-%d-%s", time.Now().UTC().Year(), uuid.NewString()[:6]),
		LeadID:           in.LeadID,
		PackageID:        in.PackageID,
		CustomPackageID:  in.CustomPackageID,
		CustomerName:     in.CustomerName,
		CustomerPhone:    in.CustomerPhone,
		CustomerEmail:    in.CustomerEmail,
		TravelMode:       in.TravelMode,
		TravelStartDate:  in.TravelStartDate,
		TravelEndDate:    in.TravelEndDate,
		AdultsCount:      in.AdultsCount,
		ChildrenCount:    in.ChildrenCount,
		TravellerDetails: in.TravellerDetails,
		BaseAmount:       in.BaseAmount,
		DiscountType:     dType,
		DiscountValue:    in.DiscountValue,
		DiscountAmount:   discountAmt,
		DiscountCode:     in.DiscountCode,
		DiscountReason:   in.DiscountReason,
		FinalAmount:      finalAmt,
		CollectedAmount:  0,
		RemainingAmount:  finalAmt,
		PaymentStatus:    "unpaid",
		PaymentEntries:   json.RawMessage(`[]`),
		BookingStatus:    "pending",
		PackageSnapshot:  snapBytes,
		SpecialRequests:  in.SpecialRequests,
		AssignedTo:       in.AssignedTo,
	})
}

type RecordOfflinePaymentInput struct {
	Stage     string `json:"stage" binding:"required,oneof=advance before_trip after_trip"`
	Amount    int    `json:"amount" binding:"required,min=1"`
	Method    string `json:"method" binding:"required,oneof=upi bank_transfer cash"`
	Reference string `json:"reference" binding:"max=120"`
	Note      string `json:"note" binding:"max=500"`
}

func (s *CRMService) RecordOfflinePayment(ctx context.Context, bookingID uuid.UUID, recordedBy string, in RecordOfflinePaymentInput) (*domain.Booking, error) {
	return s.crm.UpdateBookingTx(ctx, bookingID, func(b *domain.Booking) error {
		if b.BookingStatus == "cancelled" {
			return domain.NewValidationError("cannot record payment on a cancelled booking")
		}
		var entries []domain.OfflinePaymentEntry
		if len(b.PaymentEntries) > 0 {
			if err := json.Unmarshal(b.PaymentEntries, &entries); err != nil {
				return fmt.Errorf("corrupt payment_entries json: %w", err)
			}
		}

		entries = append(entries, domain.OfflinePaymentEntry{
			ID:         uuid.NewString(),
			Stage:      in.Stage,
			Amount:     in.Amount,
			Method:     in.Method,
			Reference:  in.Reference,
			ReceivedAt: time.Now().UTC().Format(time.RFC3339),
			RecordedBy: recordedBy,
			Note:       in.Note,
		})

		collected := 0
		for _, e := range entries {
			collected += e.Amount
		}
		if collected > b.FinalAmount {
			return domain.NewValidationError("collected amount (%d) exceeds final payable amount (%d)", collected, b.FinalAmount)
		}

		remaining := b.FinalAmount - collected
		payStatus := "partial"
		if collected == 0 {
			payStatus = "unpaid"
		} else if remaining == 0 {
			payStatus = "paid"
		}

		entriesBytes, err := json.Marshal(entries)
		if err != nil {
			return err
		}
		b.CollectedAmount = collected
		b.RemainingAmount = remaining
		b.PaymentStatus = payStatus
		b.PaymentEntries = entriesBytes
		if b.BookingStatus == "pending" && collected > 0 {
			b.BookingStatus = "confirmed"
		}
		return nil
	})
}

type UpdateLeadInput struct {
	Status          *string    `json:"status" binding:"omitempty,oneof=new contacted quote-sent booked archived"`
	Priority        *string    `json:"priority" binding:"omitempty,oneof=hot warm cold"`
	IsRead          *bool      `json:"isRead"`
	AssignedTo      *uuid.UUID `json:"assignedTo"`
	NextFollowUpAt  *time.Time `json:"nextFollowUpAt"`
	FollowUpChannel *string    `json:"followUpChannel" binding:"omitempty,oneof=call whatsapp email meeting"`
	LastContactedAt *time.Time `json:"lastContactedAt"`
	LostReason      *string    `json:"lostReason" binding:"omitempty,max=150"`
}

func (s *CRMService) UpdateLead(ctx context.Context, id uuid.UUID, in UpdateLeadInput) (*domain.Lead, error) {
	lead, err := s.crm.GetLeadByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Status != nil {
		lead.Status = *in.Status
	}
	if in.Priority != nil {
		lead.Priority = *in.Priority
	}
	if in.IsRead != nil {
		lead.IsRead = *in.IsRead
	}
	if in.AssignedTo != nil {
		lead.AssignedTo = in.AssignedTo
	}
	if in.NextFollowUpAt != nil {
		lead.NextFollowUpAt = in.NextFollowUpAt
	}
	if in.FollowUpChannel != nil {
		lead.FollowUpChannel = in.FollowUpChannel
	}
	if in.LastContactedAt != nil {
		lead.LastContactedAt = in.LastContactedAt
	}
	if in.LostReason != nil {
		lead.LostReason = in.LostReason
	}
	return s.crm.UpdateLead(ctx, lead)
}

type UpdateCustomPackageInput struct {
	Status             *string          `json:"status" binding:"omitempty,oneof=draft submitted quoted accepted expired"`
	Title              *string          `json:"title" binding:"omitempty,max=255"`
	Destination        *string          `json:"destination" binding:"omitempty,max=150"`
	CoverMediaID       *uuid.UUID       `json:"coverMediaId"`
	Gallery            *json.RawMessage `json:"gallery"`
	Travellers         *string          `json:"travellers" binding:"omitempty,max=120"`
	TravelDates        *string          `json:"travelDates" binding:"omitempty,max=150"`
	QuotedPrice        *int             `json:"quotedPrice" binding:"omitempty,min=0"`
	ValidUntil         *string          `json:"validUntil"`
	PersonalNote       *string          `json:"personalNote" binding:"omitempty,max=3000"`
	JourneyPreferences *json.RawMessage `json:"journeyPreferences"`
	PackageData        *json.RawMessage `json:"packageData"`
}

func (s *CRMService) UpdateCustomPackage(ctx context.Context, id uuid.UUID, in UpdateCustomPackageInput) (*domain.CustomPackage, error) {
	cp, err := s.crm.GetCustomPackageByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Status != nil {
		cp.Status = *in.Status
	}
	if in.Title != nil {
		cp.Title = *in.Title
	}
	if in.Destination != nil {
		cp.Destination = *in.Destination
	}
	if in.CoverMediaID != nil {
		cp.CoverMediaID = in.CoverMediaID
	}
	if in.Gallery != nil {
		cp.Gallery = *in.Gallery
	}
	if in.Travellers != nil {
		cp.Travellers = *in.Travellers
	}
	if in.TravelDates != nil {
		cp.TravelDates = *in.TravelDates
	}
	if in.QuotedPrice != nil {
		cp.QuotedPrice = *in.QuotedPrice
	}
	if in.ValidUntil != nil {
		cp.ValidUntil = in.ValidUntil
	}
	if in.PersonalNote != nil {
		cp.PersonalNote = *in.PersonalNote
	}
	if in.JourneyPreferences != nil {
		cp.JourneyPreferences = *in.JourneyPreferences
	}
	if in.PackageData != nil {
		cp.PackageData = *in.PackageData
	}
	return s.crm.UpdateCustomPackage(ctx, cp)
}

type UpdateBookingInput struct {
	BookingStatus   *string    `json:"bookingStatus" binding:"omitempty,oneof=pending confirmed in_progress completed cancelled"`
	DiscountType    *string    `json:"discountType" binding:"omitempty,oneof=none percent flat"`
	DiscountValue   *int       `json:"discountValue" binding:"omitempty,min=0"`
	DiscountCode    *string    `json:"discountCode" binding:"omitempty,max=50"`
	DiscountReason  *string    `json:"discountReason" binding:"omitempty,max=180"`
	SpecialRequests *string    `json:"specialRequests" binding:"omitempty,max=2000"`
	AssignedTo      *uuid.UUID `json:"assignedTo"`
}

func (s *CRMService) UpdateBooking(ctx context.Context, id uuid.UUID, in UpdateBookingInput) (*domain.Booking, error) {
	return s.crm.UpdateBookingTx(ctx, id, func(b *domain.Booking) error {
		if in.BookingStatus != nil {
			b.BookingStatus = *in.BookingStatus
		}
		if in.SpecialRequests != nil {
			b.SpecialRequests = *in.SpecialRequests
		}
		if in.AssignedTo != nil {
			b.AssignedTo = in.AssignedTo
		}

		recalc := false
		if in.DiscountType != nil {
			b.DiscountType = *in.DiscountType
			recalc = true
		}
		if in.DiscountValue != nil {
			b.DiscountValue = *in.DiscountValue
			recalc = true
		}
		if in.DiscountCode != nil {
			b.DiscountCode = *in.DiscountCode
		}
		if in.DiscountReason != nil {
			b.DiscountReason = *in.DiscountReason
		}
		if recalc {
			discountAmt, finalAmt := CalculateDiscount(b.BaseAmount, b.DiscountType, b.DiscountValue)
			if b.CollectedAmount > finalAmt {
				return domain.NewValidationError("new final amount (%d) cannot be less than already collected amount (%d)", finalAmt, b.CollectedAmount)
			}
			b.DiscountAmount = discountAmt
			b.FinalAmount = finalAmt
			b.RemainingAmount = finalAmt - b.CollectedAmount
			if b.CollectedAmount == 0 {
				b.PaymentStatus = "unpaid"
			} else if b.RemainingAmount == 0 {
				b.PaymentStatus = "paid"
			} else {
				b.PaymentStatus = "partial"
			}
		}
		return nil
	})
}

func (s *CRMService) GetPublicProposal(ctx context.Context, token string) (*domain.CustomPackage, error) {
	cp, err := s.crm.GetCustomPackageByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if cp.Status == "draft" {
		return nil, domain.ErrProposalDraft
	}
	if cp.Status == "expired" {
		return nil, domain.ErrProposalExpired
	}
	if cp.ValidUntil != nil && *cp.ValidUntil != "" {
		if validDate, err := time.Parse("2006-01-02", *cp.ValidUntil); err == nil {
			today := time.Now().UTC().Truncate(24 * time.Hour)
			if validDate.Before(today) {
				return nil, domain.ErrProposalExpired
			}
		}
	}
	return cp, nil
}
