CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Automatic updated_at trigger function
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 1. Admin Users
CREATE TABLE IF NOT EXISTS admin_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(120) NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'editor', 'planner')),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Media Assets
CREATE TABLE IF NOT EXISTS media_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    kind VARCHAR(20) NOT NULL CHECK (kind IN ('upload', 'url')),
    storage_key TEXT,
    public_url TEXT NOT NULL,
    mime_type VARCHAR(100),
    file_size_bytes INTEGER,
    tags TEXT[] NOT NULL DEFAULT '{}',
    uploaded_by UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Banners (every admin-uploaded banner across the site)
CREATE TABLE IF NOT EXISTS banners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    placement VARCHAR(60) NOT NULL CHECK (placement IN ('hero', 'spotlight', 'build_trip', 'why_us', 'offer_strip', 'locations_header', 'international_header')),
    market VARCHAR(20) NOT NULL CHECK (market IN ('national', 'international', 'both')),
    eyebrow VARCHAR(120) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL,
    subtitle TEXT NOT NULL DEFAULT '',
    cta_label VARCHAR(80) NOT NULL DEFAULT '',
    cta_href TEXT NOT NULL DEFAULT '',
    desktop_media_id UUID NOT NULL REFERENCES media_assets(id) ON DELETE RESTRICT,
    mobile_media_id UUID REFERENCES media_assets(id) ON DELETE SET NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Categories
CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(120) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL UNIQUE,
    title VARCHAR(180) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    media_id UUID NOT NULL REFERENCES media_assets(id) ON DELETE RESTRICT,
    is_visible BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0
);

-- 5. Locations
CREATE TABLE IF NOT EXISTS locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(120) NOT NULL UNIQUE,
    name VARCHAR(150) NOT NULL,
    region VARCHAR(150) NOT NULL,
    country VARCHAR(120) NOT NULL,
    market VARCHAR(20) NOT NULL CHECK (market IN ('domestic', 'international')),
    media_id UUID NOT NULL REFERENCES media_assets(id) ON DELETE RESTRICT,
    starting_price INTEGER NOT NULL DEFAULT 0,
    tagline TEXT NOT NULL DEFAULT '',
    is_visible BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0
);

-- 6. Packages (public, visible to all users; supports multiple category_ids)
CREATE TABLE IF NOT EXISTS packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(160) NOT NULL UNIQUE,
    trip_code VARCHAR(60) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('published', 'draft')),
    market VARCHAR(20) NOT NULL CHECK (market IN ('domestic', 'international')),
    title VARCHAR(255) NOT NULL,
    location_id UUID REFERENCES locations(id) ON DELETE SET NULL,
    category_ids UUID[] NOT NULL DEFAULT '{}',
    nights SMALLINT NOT NULL CHECK (nights >= 0),
    days SMALLINT NOT NULL CHECK (days >= 1),
    stops TEXT NOT NULL DEFAULT '',
    summary TEXT NOT NULL,
    cover_media_id UUID NOT NULL REFERENCES media_assets(id) ON DELETE RESTRICT,
    gallery JSONB NOT NULL DEFAULT '[]'::jsonb,
    rating NUMERIC(2,1) NOT NULL DEFAULT 4.8,
    reviews_count INTEGER NOT NULL DEFAULT 0,
    original_price INTEGER NOT NULL CHECK (original_price >= 0),
    default_mode VARCHAR(20) NOT NULL CHECK (default_mode IN ('Flight', 'Train', 'Bus', 'Cab')),
    modes JSONB NOT NULL DEFAULT '[]'::jsonb,
    style_tags TEXT[] NOT NULL DEFAULT '{}',
    meta_notes JSONB NOT NULL DEFAULT '{}'::jsonb,
    highlights JSONB NOT NULL DEFAULT '[]'::jsonb,
    route JSONB NOT NULL DEFAULT '[]'::jsonb,
    itinerary JSONB NOT NULL DEFAULT '[]'::jsonb,
    included JSONB NOT NULL DEFAULT '[]'::jsonb,
    excluded TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Bundles
CREATE TABLE IF NOT EXISTS bundles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug VARCHAR(160) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL CHECK (status IN ('published', 'draft')),
    name VARCHAR(200) NOT NULL,
    tagline VARCHAR(255) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    cover_media_id UUID NOT NULL REFERENCES media_assets(id) ON DELETE RESTRICT,
    package_ids UUID[] NOT NULL DEFAULT '{}',
    add_ons JSONB NOT NULL DEFAULT '[]'::jsonb,
    discount_type VARCHAR(20) NOT NULL CHECK (discount_type IN ('none', 'percent', 'flat')),
    discount_value INTEGER NOT NULL DEFAULT 0,
    homepage_placement VARCHAR(20) NOT NULL CHECK (homepage_placement IN ('none', 'national', 'international', 'both')),
    show_in_offers BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 8. Leads (every customer connects here; no customer login)
CREATE TABLE IF NOT EXISTS leads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source VARCHAR(30) NOT NULL CHECK (source IN ('package-modal', 'customize-wizard', 'build-trip-form', 'query-page', 'newsletter')),
    status VARCHAR(20) NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'contacted', 'quote-sent', 'booked', 'archived')),
    priority VARCHAR(10) NOT NULL DEFAULT 'warm' CHECK (priority IN ('hot', 'warm', 'cold')),
    is_read BOOLEAN NOT NULL DEFAULT FALSE,
    full_name VARCHAR(180) NOT NULL DEFAULT '',
    phone VARCHAR(40) NOT NULL DEFAULT '',
    email VARCHAR(255) NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    destination VARCHAR(150) NOT NULL DEFAULT '',
    budget VARCHAR(120) NOT NULL DEFAULT '',
    package_id UUID REFERENCES packages(id) ON DELETE SET NULL,
    details JSONB NOT NULL DEFAULT '[]'::jsonb,
    assigned_to UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    next_follow_up_at TIMESTAMPTZ,
    follow_up_channel VARCHAR(20) CHECK (follow_up_channel IN ('call', 'whatsapp', 'email', 'meeting')),
    last_contacted_at TIMESTAMPTZ,
    lost_reason VARCHAR(150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 9. Custom Packages (private to lead; accessed via private access_token)
CREATE TABLE IF NOT EXISTS custom_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(30) NOT NULL UNIQUE,
    access_token VARCHAR(64) NOT NULL UNIQUE,
    lead_id UUID NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
    base_package_id UUID REFERENCES packages(id) ON DELETE SET NULL,
    created_by_type VARCHAR(10) NOT NULL CHECK (created_by_type IN ('user', 'admin')),
    created_by_admin_id UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'quoted', 'accepted', 'expired')),
    title VARCHAR(255) NOT NULL,
    destination VARCHAR(150) NOT NULL,
    cover_media_id UUID REFERENCES media_assets(id) ON DELETE SET NULL,
    gallery JSONB NOT NULL DEFAULT '[]'::jsonb,
    travellers VARCHAR(120) NOT NULL DEFAULT '',
    travel_dates VARCHAR(150) NOT NULL DEFAULT '',
    quoted_price INTEGER NOT NULL DEFAULT 0,
    valid_until DATE,
    personal_note TEXT NOT NULL DEFAULT '',
    journey_preferences JSONB NOT NULL DEFAULT '{}'::jsonb,
    package_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 10. Bookings (isolated discounts + offline payments + frozen snapshot)
CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_ref VARCHAR(30) NOT NULL UNIQUE,
    lead_id UUID NOT NULL REFERENCES leads(id) ON DELETE RESTRICT,
    package_id UUID REFERENCES packages(id) ON DELETE SET NULL,
    custom_package_id UUID REFERENCES custom_packages(id) ON DELETE SET NULL,
    customer_name VARCHAR(180) NOT NULL,
    customer_phone VARCHAR(40) NOT NULL,
    customer_email VARCHAR(255) NOT NULL DEFAULT '',
    travel_mode VARCHAR(20) NOT NULL CHECK (travel_mode IN ('Flight', 'Train', 'Bus', 'Cab')),
    travel_start_date DATE NOT NULL,
    travel_end_date DATE NOT NULL,
    adults_count SMALLINT NOT NULL DEFAULT 2 CHECK (adults_count >= 1),
    children_count SMALLINT NOT NULL DEFAULT 0 CHECK (children_count >= 0),
    traveller_details JSONB NOT NULL DEFAULT '[]'::jsonb,
    base_amount INTEGER NOT NULL CHECK (base_amount >= 0),
    discount_type VARCHAR(20) NOT NULL DEFAULT 'none' CHECK (discount_type IN ('none', 'percent', 'flat')),
    discount_value INTEGER NOT NULL DEFAULT 0 CHECK (discount_value >= 0),
    discount_amount INTEGER NOT NULL DEFAULT 0 CHECK (discount_amount >= 0),
    discount_code VARCHAR(50) NOT NULL DEFAULT '',
    discount_reason VARCHAR(180) NOT NULL DEFAULT '',
    final_amount INTEGER NOT NULL CHECK (final_amount >= 0),
    collected_amount INTEGER NOT NULL DEFAULT 0 CHECK (collected_amount >= 0),
    remaining_amount INTEGER NOT NULL CHECK (remaining_amount >= 0),
    payment_status VARCHAR(20) NOT NULL DEFAULT 'unpaid' CHECK (payment_status IN ('unpaid', 'partial', 'paid')),
    payment_entries JSONB NOT NULL DEFAULT '[]'::jsonb,
    booking_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (booking_status IN ('pending', 'confirmed', 'in_progress', 'completed', 'cancelled')),
    package_snapshot JSONB NOT NULL,
    special_requests TEXT NOT NULL DEFAULT '',
    assigned_to UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 11. Follow-Ups (CRM callback queue & history for leads & bookings)
CREATE TABLE IF NOT EXISTS follow_ups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    lead_id UUID REFERENCES leads(id) ON DELETE CASCADE,
    booking_id UUID REFERENCES bookings(id) ON DELETE CASCADE,
    assigned_to UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('call', 'whatsapp', 'email', 'meeting')),
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'missed', 'cancelled')),
    scheduled_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    outcome VARCHAR(60) CHECK (outcome IN ('connected', 'no_answer', 'callback_requested', 'quote_sent', 'payment_promised', 'confirmed', 'not_interested')),
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_follow_up_target CHECK (lead_id IS NOT NULL OR booking_id IS NOT NULL)
);

-- 12. Site Configs (settings, homepage_national, homepage_international, wizard)
CREATE TABLE IF NOT EXISTS site_configs (
    key VARCHAR(60) PRIMARY KEY,
    value JSONB NOT NULL,
    updated_by UUID REFERENCES admin_users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Attach updated_at triggers
DROP TRIGGER IF EXISTS trg_banners_updated_at ON banners;
CREATE TRIGGER trg_banners_updated_at BEFORE UPDATE ON banners FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_packages_updated_at ON packages;
CREATE TRIGGER trg_packages_updated_at BEFORE UPDATE ON packages FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_bundles_updated_at ON bundles;
CREATE TRIGGER trg_bundles_updated_at BEFORE UPDATE ON bundles FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_leads_updated_at ON leads;
CREATE TRIGGER trg_leads_updated_at BEFORE UPDATE ON leads FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_custom_packages_updated_at ON custom_packages;
CREATE TRIGGER trg_custom_packages_updated_at BEFORE UPDATE ON custom_packages FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_bookings_updated_at ON bookings;
CREATE TRIGGER trg_bookings_updated_at BEFORE UPDATE ON bookings FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_site_configs_updated_at ON site_configs;
CREATE TRIGGER trg_site_configs_updated_at BEFORE UPDATE ON site_configs FOR EACH ROW EXECUTE FUNCTION set_updated_at();
