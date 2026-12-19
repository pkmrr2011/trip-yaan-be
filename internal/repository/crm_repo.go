package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/pkmrr2011/tripyaan-backend/internal/db"
	"github.com/pkmrr2011/tripyaan-backend/internal/domain"
)

type CRMRepo struct {
	pool *pgxpool.Pool
}

func NewCRMRepo(pool *pgxpool.Pool) *CRMRepo {
	return &CRMRepo{pool: pool}
}

func (r *CRMRepo) CreateLead(ctx context.Context, l *domain.Lead) (*domain.Lead, error) {
	l.Details = defaultJSON(l.Details, `[]`)
	var out domain.Lead
	err := r.pool.QueryRow(ctx, `
		INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at, lost_reason, created_at, updated_at
	`, l.Source, l.Status, l.Priority, l.IsRead, l.FullName, l.Phone, l.Email, l.Message, l.Destination, l.Budget, l.PackageID, l.Details, l.AssignedTo).
		Scan(&out.ID, &out.Source, &out.Status, &out.Priority, &out.IsRead, &out.FullName, &out.Phone, &out.Email, &out.Message, &out.Destination, &out.Budget, &out.PackageID, &out.Details, &out.AssignedTo, &out.NextFollowUpAt, &out.FollowUpChannel, &out.LastContactedAt, &out.LostReason, &out.CreatedAt, &out.UpdatedAt)
	return &out, err
}

func (r *CRMRepo) CreateLeadWithCustomPackage(ctx context.Context, l *domain.Lead, cp *domain.CustomPackage) (*domain.Lead, *domain.CustomPackage, error) {
	l.Details = defaultJSON(l.Details, `[]`)
	cp.Gallery = defaultJSON(cp.Gallery, `[]`)
	cp.JourneyPreferences = defaultJSON(cp.JourneyPreferences, `{}`)
	cp.PackageData = defaultJSON(cp.PackageData, `{}`)
	if cp.ValidUntil != nil && *cp.ValidUntil == "" {
		cp.ValidUntil = nil
	}
	if cp.Status == "" {
		cp.Status = "submitted"
	}

	var outLead domain.Lead
	var cpID uuid.UUID
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id, source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at, lost_reason, created_at, updated_at
		`, l.Source, l.Status, l.Priority, l.IsRead, l.FullName, l.Phone, l.Email, l.Message, l.Destination, l.Budget, l.PackageID, l.Details, l.AssignedTo).
			Scan(&outLead.ID, &outLead.Source, &outLead.Status, &outLead.Priority, &outLead.IsRead, &outLead.FullName, &outLead.Phone, &outLead.Email, &outLead.Message, &outLead.Destination, &outLead.Budget, &outLead.PackageID, &outLead.Details, &outLead.AssignedTo, &outLead.NextFollowUpAt, &outLead.FollowUpChannel, &outLead.LastContactedAt, &outLead.LostReason, &outLead.CreatedAt, &outLead.UpdatedAt); err != nil {
			return err
		}

		cp.LeadID = outLead.ID
		if err := tx.QueryRow(ctx, `
			INSERT INTO custom_packages (
				code, access_token, lead_id, base_package_id, created_by_type, created_by_admin_id,
				status, title, destination, cover_media_id, gallery, travellers, travel_dates,
				quoted_price, valid_until, personal_note, journey_preferences, package_data
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
			RETURNING id
		`, cp.Code, cp.AccessToken, cp.LeadID, cp.BasePackageID, cp.CreatedByType, cp.CreatedByAdminID,
			cp.Status, cp.Title, cp.Destination, cp.CoverMediaID, cp.Gallery, cp.Travellers, cp.TravelDates,
			cp.QuotedPrice, cp.ValidUntil, cp.PersonalNote, cp.JourneyPreferences, cp.PackageData).Scan(&cpID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	outCP, err := r.GetCustomPackageByID(ctx, cpID)
	if err != nil {
		return nil, nil, err
	}
	return &outLead, outCP, nil
}

func (r *CRMRepo) GetLeadByID(ctx context.Context, id uuid.UUID) (*domain.Lead, error) {
	var l domain.Lead
	err := r.pool.QueryRow(ctx, `
		SELECT id, source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at, lost_reason, created_at, updated_at
		FROM leads WHERE id = $1
	`, id).Scan(&l.ID, &l.Source, &l.Status, &l.Priority, &l.IsRead, &l.FullName, &l.Phone, &l.Email, &l.Message, &l.Destination, &l.Budget, &l.PackageID, &l.Details, &l.AssignedTo, &l.NextFollowUpAt, &l.FollowUpChannel, &l.LastContactedAt, &l.LostReason, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &l, err
}

func (r *CRMRepo) ListLeads(ctx context.Context, status string, assignedTo *uuid.UUID, limit, offset int) ([]domain.Lead, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at, lost_reason, created_at, updated_at
		FROM leads
		WHERE ($1 = '' OR status = $1)
		  AND ($2::uuid IS NULL OR assigned_to = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, status, assignedTo, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Lead, 0)
	for rows.Next() {
		var l domain.Lead
		if err := rows.Scan(&l.ID, &l.Source, &l.Status, &l.Priority, &l.IsRead, &l.FullName, &l.Phone, &l.Email, &l.Message, &l.Destination, &l.Budget, &l.PackageID, &l.Details, &l.AssignedTo, &l.NextFollowUpAt, &l.FollowUpChannel, &l.LastContactedAt, &l.LostReason, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *CRMRepo) UpdateLead(ctx context.Context, l *domain.Lead) (*domain.Lead, error) {
	var out domain.Lead
	err := r.pool.QueryRow(ctx, `
		UPDATE leads
		SET status=$2, priority=$3, is_read=$4, assigned_to=$5, next_follow_up_at=$6, follow_up_channel=$7, last_contacted_at=$8, lost_reason=$9
		WHERE id=$1
		RETURNING id, source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at, lost_reason, created_at, updated_at
	`, l.ID, l.Status, l.Priority, l.IsRead, l.AssignedTo, l.NextFollowUpAt, l.FollowUpChannel, l.LastContactedAt, l.LostReason).
		Scan(&out.ID, &out.Source, &out.Status, &out.Priority, &out.IsRead, &out.FullName, &out.Phone, &out.Email, &out.Message, &out.Destination, &out.Budget, &out.PackageID, &out.Details, &out.AssignedTo, &out.NextFollowUpAt, &out.FollowUpChannel, &out.LastContactedAt, &out.LostReason, &out.CreatedAt, &out.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &out, err
}

func (r *CRMRepo) CreateCustomPackage(ctx context.Context, cp *domain.CustomPackage) (*domain.CustomPackage, error) {
	cp.Gallery = defaultJSON(cp.Gallery, `[]`)
	cp.JourneyPreferences = defaultJSON(cp.JourneyPreferences, `{}`)
	cp.PackageData = defaultJSON(cp.PackageData, `{}`)
	if cp.ValidUntil != nil && *cp.ValidUntil == "" {
		cp.ValidUntil = nil
	}
	if cp.Status == "" {
		cp.Status = "draft"
	}

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, `
		INSERT INTO custom_packages (
			code, access_token, lead_id, base_package_id, created_by_type, created_by_admin_id,
			status, title, destination, cover_media_id, gallery, travellers, travel_dates,
			quoted_price, valid_until, personal_note, journey_preferences, package_data
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
		RETURNING id
	`, cp.Code, cp.AccessToken, cp.LeadID, cp.BasePackageID, cp.CreatedByType, cp.CreatedByAdminID,
		cp.Status, cp.Title, cp.Destination, cp.CoverMediaID, cp.Gallery, cp.Travellers, cp.TravelDates,
		cp.QuotedPrice, cp.ValidUntil, cp.PersonalNote, cp.JourneyPreferences, cp.PackageData).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetCustomPackageByID(ctx, id)
}

func (r *CRMRepo) GetCustomPackageByID(ctx context.Context, id uuid.UUID) (*domain.CustomPackage, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT cp.id, cp.code, cp.access_token, cp.lead_id, cp.base_package_id, cp.created_by_type, cp.created_by_admin_id,
		       cp.status, cp.title, cp.destination, cp.cover_media_id, m.public_url, cp.gallery, cp.travellers, cp.travel_dates,
		       cp.quoted_price, cp.valid_until::text, cp.personal_note, cp.journey_preferences, cp.package_data,
		       cp.created_at, cp.updated_at
		FROM custom_packages cp
		LEFT JOIN media_assets m ON m.id = cp.cover_media_id
		WHERE cp.id = $1
	`, id)
	cp, err := scanCustomPackage(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cp, err
}

func (r *CRMRepo) GetCustomPackageByToken(ctx context.Context, token string) (*domain.CustomPackage, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT cp.id, cp.code, cp.access_token, cp.lead_id, cp.base_package_id, cp.created_by_type, cp.created_by_admin_id,
		       cp.status, cp.title, cp.destination, cp.cover_media_id, m.public_url, cp.gallery, cp.travellers, cp.travel_dates,
		       cp.quoted_price, cp.valid_until::text, cp.personal_note, cp.journey_preferences, cp.package_data,
		       cp.created_at, cp.updated_at
		FROM custom_packages cp
		LEFT JOIN media_assets m ON m.id = cp.cover_media_id
		WHERE cp.access_token = $1
	`, token)
	cp, err := scanCustomPackage(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return cp, err
}

func (r *CRMRepo) ListCustomPackages(ctx context.Context, leadID *uuid.UUID, limit, offset int) ([]domain.CustomPackage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT cp.id, cp.code, cp.access_token, cp.lead_id, cp.base_package_id, cp.created_by_type, cp.created_by_admin_id,
		       cp.status, cp.title, cp.destination, cp.cover_media_id, m.public_url, cp.gallery, cp.travellers, cp.travel_dates,
		       cp.quoted_price, cp.valid_until::text, cp.personal_note, cp.journey_preferences, cp.package_data,
		       cp.created_at, cp.updated_at
		FROM custom_packages cp
		LEFT JOIN media_assets m ON m.id = cp.cover_media_id
		WHERE ($1::uuid IS NULL OR cp.lead_id = $1)
		ORDER BY cp.updated_at DESC
		LIMIT $2 OFFSET $3
	`, leadID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CustomPackage, 0)
	for rows.Next() {
		cp, err := scanCustomPackage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *cp)
	}
	return out, rows.Err()
}

func (r *CRMRepo) UpdateCustomPackage(ctx context.Context, cp *domain.CustomPackage) (*domain.CustomPackage, error) {
	cp.Gallery = defaultJSON(cp.Gallery, `[]`)
	cp.JourneyPreferences = defaultJSON(cp.JourneyPreferences, `{}`)
	cp.PackageData = defaultJSON(cp.PackageData, `{}`)
	if cp.ValidUntil != nil && *cp.ValidUntil == "" {
		cp.ValidUntil = nil
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE custom_packages
		SET status=$2, title=$3, destination=$4, cover_media_id=$5, gallery=$6, travellers=$7, travel_dates=$8,
		    quoted_price=$9, valid_until=$10, personal_note=$11, journey_preferences=$12, package_data=$13
		WHERE id=$1
	`, cp.ID, cp.Status, cp.Title, cp.Destination, cp.CoverMediaID, cp.Gallery, cp.Travellers, cp.TravelDates,
		cp.QuotedPrice, cp.ValidUntil, cp.PersonalNote, cp.JourneyPreferences, cp.PackageData)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetCustomPackageByID(ctx, cp.ID)
}

func (r *CRMRepo) CreateBooking(ctx context.Context, b *domain.Booking) (*domain.Booking, error) {
	b.TravellerDetails = defaultJSON(b.TravellerDetails, `[]`)
	b.PaymentEntries = defaultJSON(b.PaymentEntries, `[]`)
	b.PackageSnapshot = defaultJSON(b.PackageSnapshot, `{}`)

	var id uuid.UUID
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO bookings (
				booking_ref, lead_id, package_id, custom_package_id,
				customer_name, customer_phone, customer_email, travel_mode,
				travel_start_date, travel_end_date, adults_count, children_count, traveller_details,
				base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
				final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
				booking_status, package_snapshot, special_requests, assigned_to
			) VALUES (
				$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28
			) RETURNING id
		`, b.BookingRef, b.LeadID, b.PackageID, b.CustomPackageID,
			b.CustomerName, b.CustomerPhone, b.CustomerEmail, b.TravelMode,
			b.TravelStartDate, b.TravelEndDate, b.AdultsCount, b.ChildrenCount, b.TravellerDetails,
			b.BaseAmount, b.DiscountType, b.DiscountValue, b.DiscountAmount, b.DiscountCode, b.DiscountReason,
			b.FinalAmount, b.CollectedAmount, b.RemainingAmount, b.PaymentStatus, b.PaymentEntries,
			b.BookingStatus, b.PackageSnapshot, b.SpecialRequests, b.AssignedTo).Scan(&id); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE leads SET status = 'booked' WHERE id = $1`, b.LeadID); err != nil {
			return err
		}
		if b.CustomPackageID != nil {
			if _, err := tx.Exec(ctx, `UPDATE custom_packages SET status = 'accepted' WHERE id = $1`, *b.CustomPackageID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetBookingByID(ctx, id)
}

func (r *CRMRepo) GetBookingByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, booking_ref, lead_id, package_id, custom_package_id,
		       customer_name, customer_phone, customer_email, travel_mode,
		       travel_start_date::text, travel_end_date::text, adults_count, children_count, traveller_details,
		       base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
		       final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
		       booking_status, package_snapshot, special_requests, assigned_to, created_at, updated_at
		FROM bookings WHERE id = $1
	`, id)
	b, err := scanBooking(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return b, err
}

func (r *CRMRepo) ListBookings(ctx context.Context, status, paymentStatus string, limit, offset int) ([]domain.Booking, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, booking_ref, lead_id, package_id, custom_package_id,
		       customer_name, customer_phone, customer_email, travel_mode,
		       travel_start_date::text, travel_end_date::text, adults_count, children_count, traveller_details,
		       base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
		       final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
		       booking_status, package_snapshot, special_requests, assigned_to, created_at, updated_at
		FROM bookings
		WHERE ($1 = '' OR booking_status = $1)
		  AND ($2 = '' OR payment_status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, status, paymentStatus, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Booking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (r *CRMRepo) UpdateBooking(ctx context.Context, b *domain.Booking) (*domain.Booking, error) {
	b.PaymentEntries = defaultJSON(b.PaymentEntries, `[]`)
	tag, err := r.pool.Exec(ctx, `
		UPDATE bookings
		SET discount_type=$2, discount_value=$3, discount_amount=$4, discount_code=$5, discount_reason=$6,
		    final_amount=$7, collected_amount=$8, remaining_amount=$9, payment_status=$10, payment_entries=$11,
		    booking_status=$12, special_requests=$13, assigned_to=$14
		WHERE id=$1
	`, b.ID, b.DiscountType, b.DiscountValue, b.DiscountAmount, b.DiscountCode, b.DiscountReason,
		b.FinalAmount, b.CollectedAmount, b.RemainingAmount, b.PaymentStatus, b.PaymentEntries,
		b.BookingStatus, b.SpecialRequests, b.AssignedTo)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetBookingByID(ctx, b.ID)
}

// UpdateBookingTx locks the booking row with SELECT ... FOR UPDATE, applies fn, and persists updates atomically.
func (r *CRMRepo) UpdateBookingTx(ctx context.Context, id uuid.UUID, fn func(b *domain.Booking) error) (*domain.Booking, error) {
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			SELECT id, booking_ref, lead_id, package_id, custom_package_id,
			       customer_name, customer_phone, customer_email, travel_mode,
			       travel_start_date::text, travel_end_date::text, adults_count, children_count, traveller_details,
			       base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
			       final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
			       booking_status, package_snapshot, special_requests, assigned_to, created_at, updated_at
			FROM bookings WHERE id = $1 FOR UPDATE
		`, id)
		b, err := scanBooking(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}

		if err := fn(b); err != nil {
			return err
		}

		b.PaymentEntries = defaultJSON(b.PaymentEntries, `[]`)
		_, err = tx.Exec(ctx, `
			UPDATE bookings
			SET discount_type=$2, discount_value=$3, discount_amount=$4, discount_code=$5, discount_reason=$6,
			    final_amount=$7, collected_amount=$8, remaining_amount=$9, payment_status=$10, payment_entries=$11,
			    booking_status=$12, special_requests=$13, assigned_to=$14
			WHERE id=$1
		`, b.ID, b.DiscountType, b.DiscountValue, b.DiscountAmount, b.DiscountCode, b.DiscountReason,
			b.FinalAmount, b.CollectedAmount, b.RemainingAmount, b.PaymentStatus, b.PaymentEntries,
			b.BookingStatus, b.SpecialRequests, b.AssignedTo)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetBookingByID(ctx, id)
}

func (r *CRMRepo) CreateFollowUp(ctx context.Context, f *domain.FollowUp) (*domain.FollowUp, error) {
	var out domain.FollowUp
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO follow_ups (lead_id, booking_id, assigned_to, channel, status, scheduled_at, note)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, lead_id, booking_id, assigned_to, channel, status, scheduled_at, completed_at, outcome, note, created_at
		`, f.LeadID, f.BookingID, f.AssignedTo, f.Channel, f.Status, f.ScheduledAt, f.Note).
			Scan(&out.ID, &out.LeadID, &out.BookingID, &out.AssignedTo, &out.Channel, &out.Status, &out.ScheduledAt, &out.CompletedAt, &out.Outcome, &out.Note, &out.CreatedAt); err != nil {
			return err
		}
		if f.LeadID != nil {
			if _, err := tx.Exec(ctx, `
				UPDATE leads SET next_follow_up_at = $2, follow_up_channel = $3 WHERE id = $1
			`, *f.LeadID, f.ScheduledAt, f.Channel); err != nil {
				return err
			}
		}
		return nil
	})
	return &out, err
}

func (r *CRMRepo) ListFollowUpQueue(ctx context.Context, assignedTo *uuid.UUID, status string, dueBefore *time.Time, limit int) ([]domain.FollowUp, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, lead_id, booking_id, assigned_to, channel, status, scheduled_at, completed_at, outcome, note, created_at
		FROM follow_ups
		WHERE ($1::uuid IS NULL OR assigned_to = $1)
		  AND ($2 = '' OR status = $2)
		  AND ($3::timestamptz IS NULL OR scheduled_at <= $3)
		ORDER BY scheduled_at ASC
		LIMIT $4
	`, assignedTo, status, dueBefore, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.FollowUp, 0)
	for rows.Next() {
		var f domain.FollowUp
		if err := rows.Scan(&f.ID, &f.LeadID, &f.BookingID, &f.AssignedTo, &f.Channel, &f.Status, &f.ScheduledAt, &f.CompletedAt, &f.Outcome, &f.Note, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (r *CRMRepo) CompleteFollowUp(ctx context.Context, id uuid.UUID, outcome, note string) (*domain.FollowUp, error) {
	var out domain.FollowUp
	err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			UPDATE follow_ups
			SET status = 'completed', completed_at = NOW(), outcome = $2, note = CASE WHEN $3 <> '' THEN $3 ELSE note END
			WHERE id = $1
			RETURNING id, lead_id, booking_id, assigned_to, channel, status, scheduled_at, completed_at, outcome, note, created_at
		`, id, outcome, note).
			Scan(&out.ID, &out.LeadID, &out.BookingID, &out.AssignedTo, &out.Channel, &out.Status, &out.ScheduledAt, &out.CompletedAt, &out.Outcome, &out.Note, &out.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if out.LeadID != nil {
			if _, err := tx.Exec(ctx, `UPDATE leads SET last_contacted_at = NOW() WHERE id = $1`, *out.LeadID); err != nil {
				return err
			}
		}
		return nil
	})
	return &out, err
}

func scanCustomPackage(row rowScanner) (*domain.CustomPackage, error) {
	var cp domain.CustomPackage
	err := row.Scan(
		&cp.ID, &cp.Code, &cp.AccessToken, &cp.LeadID, &cp.BasePackageID, &cp.CreatedByType, &cp.CreatedByAdminID,
		&cp.Status, &cp.Title, &cp.Destination, &cp.CoverMediaID, &cp.CoverImageURL, &cp.Gallery, &cp.Travellers, &cp.TravelDates,
		&cp.QuotedPrice, &cp.ValidUntil, &cp.PersonalNote, &cp.JourneyPreferences, &cp.PackageData,
		&cp.CreatedAt, &cp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

func scanBooking(row rowScanner) (*domain.Booking, error) {
	var b domain.Booking
	err := row.Scan(
		&b.ID, &b.BookingRef, &b.LeadID, &b.PackageID, &b.CustomPackageID,
		&b.CustomerName, &b.CustomerPhone, &b.CustomerEmail, &b.TravelMode,
		&b.TravelStartDate, &b.TravelEndDate, &b.AdultsCount, &b.ChildrenCount, &b.TravellerDetails,
		&b.BaseAmount, &b.DiscountType, &b.DiscountValue, &b.DiscountAmount, &b.DiscountCode, &b.DiscountReason,
		&b.FinalAmount, &b.CollectedAmount, &b.RemainingAmount, &b.PaymentStatus, &b.PaymentEntries,
		&b.BookingStatus, &b.PackageSnapshot, &b.SpecialRequests, &b.AssignedTo, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &b, nil
}
