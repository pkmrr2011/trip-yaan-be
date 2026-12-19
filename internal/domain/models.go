package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AdminUser struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"isActive"`
	CreatedAt    time.Time `json:"createdAt"`
}

type MediaAsset struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Kind          string     `json:"kind"`
	StorageKey    *string    `json:"storageKey,omitempty"`
	PublicURL     string     `json:"publicUrl"`
	MimeType      *string    `json:"mimeType,omitempty"`
	FileSizeBytes *int       `json:"fileSizeBytes,omitempty"`
	Tags          []string   `json:"tags"`
	UploadedBy    *uuid.UUID `json:"uploadedBy,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type Banner struct {
	ID               uuid.UUID  `json:"id"`
	Placement        string     `json:"placement"`
	Market           string     `json:"market"`
	Eyebrow          string     `json:"eyebrow"`
	Title            string     `json:"title"`
	Subtitle         string     `json:"subtitle"`
	CTALabel         string     `json:"ctaLabel"`
	CTAHref          string     `json:"ctaHref"`
	DesktopMediaID   uuid.UUID  `json:"desktopMediaId"`
	DesktopImageURL  string     `json:"desktopImageUrl,omitempty"`
	MobileMediaID    *uuid.UUID `json:"mobileMediaId,omitempty"`
	MobileImageURL   *string    `json:"mobileImageUrl,omitempty"`
	SortOrder        int        `json:"sortOrder"`
	IsActive         bool       `json:"isActive"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type Category struct {
	ID          uuid.UUID `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	MediaID     uuid.UUID `json:"mediaId"`
	ImageURL    string    `json:"imageUrl,omitempty"`
	IsVisible   bool      `json:"isVisible"`
	SortOrder   int       `json:"sortOrder"`
}

type Location struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Region        string    `json:"region"`
	Country       string    `json:"country"`
	Market        string    `json:"market"`
	MediaID       uuid.UUID `json:"mediaId"`
	ImageURL      string    `json:"imageUrl,omitempty"`
	StartingPrice int       `json:"startingPrice"`
	Tagline       string    `json:"tagline"`
	IsVisible     bool      `json:"isVisible"`
	SortOrder     int       `json:"sortOrder"`
}

type Package struct {
	ID            uuid.UUID       `json:"id"`
	Slug          string          `json:"slug"`
	TripCode      string          `json:"tripCode"`
	Status        string          `json:"status"`
	Market        string          `json:"market"`
	Title         string          `json:"title"`
	LocationID    *uuid.UUID      `json:"locationId,omitempty"`
	CategoryIDs   []uuid.UUID     `json:"categoryIds"`
	Nights        int16           `json:"nights"`
	Days          int16           `json:"days"`
	Stops         string          `json:"stops"`
	Summary       string          `json:"summary"`
	CoverMediaID  uuid.UUID       `json:"coverMediaId"`
	CoverImageURL string          `json:"coverImageUrl,omitempty"`
	Gallery       json.RawMessage `json:"gallery"`
	Rating        float64         `json:"rating"`
	ReviewsCount  int             `json:"reviewsCount"`
	OriginalPrice int             `json:"originalPrice"`
	DefaultMode   string          `json:"defaultMode"`
	Modes         json.RawMessage `json:"modes"`
	StyleTags     []string        `json:"styleTags"`
	MetaNotes     json.RawMessage `json:"metaNotes"`
	Highlights    json.RawMessage `json:"highlights"`
	Route         json.RawMessage `json:"route"`
	Itinerary     json.RawMessage `json:"itinerary"`
	Included      json.RawMessage `json:"included"`
	Excluded      []string        `json:"excluded"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

type Bundle struct {
	ID                 uuid.UUID       `json:"id"`
	Slug               string          `json:"slug"`
	Status             string          `json:"status"`
	Name               string          `json:"name"`
	Tagline            string          `json:"tagline"`
	Description        string          `json:"description"`
	CoverMediaID       uuid.UUID       `json:"coverMediaId"`
	CoverImageURL      string          `json:"coverImageUrl,omitempty"`
	PackageIDs         []uuid.UUID     `json:"packageIds"`
	AddOns             json.RawMessage `json:"addOns"`
	DiscountType       string          `json:"discountType"`
	DiscountValue      int             `json:"discountValue"`
	HomepagePlacement  string          `json:"homepagePlacement"`
	ShowInOffers       bool            `json:"showInOffers"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type Lead struct {
	ID              uuid.UUID       `json:"id"`
	Source          string          `json:"source"`
	Status          string          `json:"status"`
	Priority        string          `json:"priority"`
	IsRead          bool            `json:"isRead"`
	FullName        string          `json:"fullName"`
	Phone           string          `json:"phone"`
	Email           string          `json:"email"`
	Message         string          `json:"message"`
	Destination     string          `json:"destination"`
	Budget          string          `json:"budget"`
	PackageID       *uuid.UUID      `json:"packageId,omitempty"`
	Details         json.RawMessage `json:"details"`
	AssignedTo      *uuid.UUID      `json:"assignedTo,omitempty"`
	NextFollowUpAt  *time.Time      `json:"nextFollowUpAt,omitempty"`
	FollowUpChannel *string         `json:"followUpChannel,omitempty"`
	LastContactedAt *time.Time      `json:"lastContactedAt,omitempty"`
	LostReason      *string         `json:"lostReason,omitempty"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}

type CustomPackage struct {
	ID                 uuid.UUID       `json:"id"`
	Code               string          `json:"code"`
	AccessToken        string          `json:"accessToken,omitempty"`
	LeadID             uuid.UUID       `json:"leadId"`
	BasePackageID      *uuid.UUID      `json:"basePackageId,omitempty"`
	CreatedByType      string          `json:"createdByType"`
	CreatedByAdminID   *uuid.UUID      `json:"createdByAdminId,omitempty"`
	Status             string          `json:"status"`
	Title              string          `json:"title"`
	Destination        string          `json:"destination"`
	CoverMediaID       *uuid.UUID      `json:"coverMediaId,omitempty"`
	CoverImageURL      *string         `json:"coverImageUrl,omitempty"`
	Gallery            json.RawMessage `json:"gallery"`
	Travellers         string          `json:"travellers"`
	TravelDates        string          `json:"travelDates"`
	QuotedPrice        int             `json:"quotedPrice"`
	ValidUntil         *string         `json:"validUntil,omitempty"`
	PersonalNote       string          `json:"personalNote"`
	JourneyPreferences json.RawMessage `json:"journeyPreferences"`
	PackageData        json.RawMessage `json:"packageData"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type OfflinePaymentEntry struct {
	ID         string `json:"id"`
	Stage      string `json:"stage"` // advance | before_trip | after_trip
	Amount     int    `json:"amount"`
	Method     string `json:"method"` // upi | bank_transfer | cash
	Reference  string `json:"reference"`
	ReceivedAt string `json:"receivedAt"`
	RecordedBy string `json:"recordedBy"`
	Note       string `json:"note"`
}

type Booking struct {
	ID               uuid.UUID       `json:"id"`
	BookingRef       string          `json:"bookingRef"`
	LeadID           uuid.UUID       `json:"leadId"`
	PackageID        *uuid.UUID      `json:"packageId,omitempty"`
	CustomPackageID  *uuid.UUID      `json:"customPackageId,omitempty"`
	CustomerName     string          `json:"customerName"`
	CustomerPhone    string          `json:"customerPhone"`
	CustomerEmail    string          `json:"customerEmail"`
	TravelMode       string          `json:"travelMode"`
	TravelStartDate  string          `json:"travelStartDate"`
	TravelEndDate    string          `json:"travelEndDate"`
	AdultsCount      int16           `json:"adultsCount"`
	ChildrenCount    int16           `json:"childrenCount"`
	TravellerDetails json.RawMessage `json:"travellerDetails"`
	BaseAmount       int             `json:"baseAmount"`
	DiscountType     string          `json:"discountType"`
	DiscountValue    int             `json:"discountValue"`
	DiscountAmount   int             `json:"discountAmount"`
	DiscountCode     string          `json:"discountCode"`
	DiscountReason   string          `json:"discountReason"`
	FinalAmount      int             `json:"finalAmount"`
	CollectedAmount  int             `json:"collectedAmount"`
	RemainingAmount  int             `json:"remainingAmount"`
	PaymentStatus    string          `json:"paymentStatus"`
	PaymentEntries   json.RawMessage `json:"paymentEntries"`
	BookingStatus    string          `json:"bookingStatus"`
	PackageSnapshot  json.RawMessage `json:"packageSnapshot"`
	SpecialRequests  string          `json:"specialRequests"`
	AssignedTo       *uuid.UUID      `json:"assignedTo,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
	UpdatedAt        time.Time       `json:"updatedAt"`
}

type FollowUp struct {
	ID          uuid.UUID  `json:"id"`
	LeadID      *uuid.UUID `json:"leadId,omitempty"`
	BookingID   *uuid.UUID `json:"bookingId,omitempty"`
	AssignedTo  *uuid.UUID `json:"assignedTo,omitempty"`
	Channel     string     `json:"channel"`
	Status      string     `json:"status"`
	ScheduledAt time.Time  `json:"scheduledAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	Outcome     *string    `json:"outcome,omitempty"`
	Note        string     `json:"note"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type SiteConfig struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedBy *uuid.UUID      `json:"updatedBy,omitempty"`
	UpdatedAt time.Time       `json:"updatedAt"`
}
