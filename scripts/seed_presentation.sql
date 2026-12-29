-- TripYaan Full Presentation Seed Script (Idempotent)
-- Populates staff users, extra banners, realistic CRM leads, private custom packages,
-- confirmed/partial/unpaid bookings with offline payment entries, and follow-up queue items,
-- all linked cleanly via real foreign keys to existing packages and media_assets.

BEGIN;

-- 1. Additional Staff Users (Content Editor & Travel Planners)
-- Password for all demo staff: ChangeMe123! (same Argon2id hash as admin@tripyaan.com)
INSERT INTO admin_users (email, name, password_hash, role, is_active)
SELECT 'riya@tripyaan.com', 'Riya Sharma (Content Editor)', password_hash, 'editor', TRUE
FROM admin_users WHERE email = 'admin@tripyaan.com'
ON CONFLICT (email) DO NOTHING;

INSERT INTO admin_users (email, name, password_hash, role, is_active)
SELECT 'kabir@tripyaan.com', 'Kabir Verma (Travel Planner)', password_hash, 'planner', TRUE
FROM admin_users WHERE email = 'admin@tripyaan.com'
ON CONFLICT (email) DO NOTHING;

INSERT INTO admin_users (email, name, password_hash, role, is_active)
SELECT 'neha@tripyaan.com', 'Neha Kapoor (Travel Planner)', password_hash, 'planner', TRUE
FROM admin_users WHERE email = 'admin@tripyaan.com'
ON CONFLICT (email) DO NOTHING;

-- 2. Extra Banner Placements (offer_strip, locations_header, international_header)
INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Offer Strip Summer Banner', 'url', 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=1800&q=80', ARRAY['banner','offer']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=1800&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Locations Header Mountains', 'url', 'https://images.unsplash.com/photo-1506905925346-21bda4d32df4?auto=format&fit=crop&w=1800&q=80', ARRAY['banner','locations']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1506905925346-21bda4d32df4?auto=format&fit=crop&w=1800&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'International Header Europe', 'url', 'https://images.unsplash.com/photo-1499856871958-5b9627545d1a?auto=format&fit=crop&w=1800&q=80', ARRAY['banner','international']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1499856871958-5b9627545d1a?auto=format&fit=crop&w=1800&q=80');

INSERT INTO banners (placement, market, eyebrow, title, subtitle, cta_label, cta_href, desktop_media_id, sort_order, is_active)
SELECT 'offer_strip', 'both', 'EARLY BIRD 2026', 'Save up to 15% on curated summer & monsoon escapes', 'Lock in handpicked stays and private transfers before peak season.', 'Explore Bundles', '/locations?category=All%20Trips',
       (SELECT id FROM media_assets ORDER BY created_at LIMIT 1), 1, TRUE
WHERE NOT EXISTS (SELECT 1 FROM banners WHERE placement = 'offer_strip');

INSERT INTO banners (placement, market, eyebrow, title, subtitle, cta_label, cta_href, desktop_media_id, sort_order, is_active)
SELECT 'locations_header', 'national', 'EXPLORE INDIA', 'Handcrafted journeys across mountains, coasts & heritage', 'Filter by destination, mood, or travel mode — Flight, Train, Bus, or Cab.', 'Build Custom Trip', '/customize/destination',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1506905925346%' LIMIT 1), 1, TRUE
WHERE NOT EXISTS (SELECT 1 FROM banners WHERE placement = 'locations_header');

INSERT INTO banners (placement, market, eyebrow, title, subtitle, cta_label, cta_href, desktop_media_id, sort_order, is_active)
SELECT 'international_header', 'international', 'GLOBAL ESCAPES', 'Thoughtfully paced international holidays', 'Visa guidance, boutique hotels, and seamless airport transfers included.', 'Plan International Trip', '/customize/destination',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1499856871958%' LIMIT 1), 1, TRUE
WHERE NOT EXISTS (SELECT 1 FROM banners WHERE placement = 'international_header');

-- 3. Realistic Customer Leads (linked to real packages & planners)
DO $$
DECLARE
    v_kabir UUID;
    v_neha UUID;
    v_admin UUID;
    v_pkg_kashmir UUID;
    v_pkg_kerala UUID;
    v_pkg_bali UUID;
    v_pkg_dubai UUID;
    v_pkg_goa UUID;
    v_cover_kashmir UUID;
    v_cover_bali UUID;

    v_lead_1 UUID;
    v_lead_2 UUID;
    v_lead_3 UUID;
    v_lead_4 UUID;
    v_lead_5 UUID;
    v_lead_6 UUID;
    v_lead_7 UUID;

    v_cp_1 UUID;
    v_cp_2 UUID;
    v_cp_3 UUID;

    v_bk_1 UUID;
    v_bk_2 UUID;
    v_bk_3 UUID;
    v_bk_4 UUID;
BEGIN
    -- Skip if presentation leads already exist
    IF EXISTS (SELECT 1 FROM leads WHERE email = 'aarav.mehta@example.com') THEN
        RETURN;
    END IF;

    SELECT id INTO v_admin FROM admin_users WHERE email = 'admin@tripyaan.com' LIMIT 1;
    SELECT id INTO v_kabir FROM admin_users WHERE email = 'kabir@tripyaan.com' LIMIT 1;
    SELECT id INTO v_neha FROM admin_users WHERE email = 'neha@tripyaan.com' LIMIT 1;

    SELECT id, cover_media_id INTO v_pkg_kashmir, v_cover_kashmir FROM packages WHERE slug = 'kashmir-valley-in-bloom' LIMIT 1;
    SELECT id INTO v_pkg_kerala FROM packages WHERE slug = 'kerala-backwater-bliss' LIMIT 1;
    SELECT id, cover_media_id INTO v_pkg_bali, v_cover_bali FROM packages WHERE slug = 'bali-soul-circuit' LIMIT 1;
    SELECT id INTO v_pkg_dubai FROM packages WHERE slug = 'dubai-city-glow' LIMIT 1;
    SELECT id INTO v_pkg_goa FROM packages WHERE slug = 'goa-beach-escape' LIMIT 1;

    -- Lead 1: Hot honeymoon lead -> Custom Package Quoted & Booked
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at)
    VALUES (
        'customize-wizard', 'booked', 'hot', TRUE,
        'Aarav Mehta', '+91 98112 45091', 'aarav.mehta@example.com',
        'Looking for a private honeymoon itinerary in Kashmir with a luxury Dal Lake houseboat and Gulmarg gondola tickets.',
        'Kashmir', '₹80,000 – ₹1,20,000', v_pkg_kashmir,
        '[{"label":"Travellers","value":"2 Adults"},{"label":"Occasion","value":"Honeymoon"},{"label":"Pace","value":"Relaxed"},{"label":"Stay","value":"4-Star Boutique + Houseboat"}]'::jsonb,
        v_kabir, NOW() + INTERVAL '2 days', 'whatsapp', NOW() - INTERVAL '1 day'
    ) RETURNING id INTO v_lead_1;

    -- Lead 2: Hot international Bali lead -> Quote Sent
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at)
    VALUES (
        'customize-wizard', 'quote-sent', 'hot', TRUE,
        'Priya Nair', '+91 98450 77821', 'priya.nair@example.com',
        'Celebrating our 5th anniversary in Bali. Want Ubud private pool villa + Nusa Penida day tour.',
        'Bali, Indonesia', '₹1,40,000 – ₹1,80,000', v_pkg_bali,
        '[{"label":"Travellers","value":"2 Adults"},{"label":"Occasion","value":"Anniversary"},{"label":"Departure","value":"Bengaluru"},{"label":"Food","value":"Vegetarian"}]'::jsonb,
        v_neha, NOW() + INTERVAL '3 hours', 'call', NOW() - INTERVAL '18 hours'
    ) RETURNING id INTO v_lead_2;

    -- Lead 3: Family Kerala booking -> Booked
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at)
    VALUES (
        'package-modal', 'booked', 'warm', TRUE,
        'Rohan Deshmukh', '+91 97654 31209', 'rohan.deshmukh@example.com',
        'Family trip with parents and 1 child. Need comfortable Innova Crysta and ground-floor rooms in Munnar & Alleppey.',
        'Kerala', '₹90,000 – ₹1,10,000', v_pkg_kerala,
        '[{"label":"Travellers","value":"4 Adults, 1 Child (7 yrs)"},{"label":"Departure","value":"Pune"}]'::jsonb,
        v_kabir, NOW() + INTERVAL '5 days', 'call', NOW() - INTERVAL '2 days'
    ) RETURNING id INTO v_lead_3;

    -- Lead 4: Dubai family inquiry -> Booked (Partial Payment)
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at)
    VALUES (
        'build-trip-form', 'booked', 'hot', TRUE,
        'Simran Kaur', '+91 99104 88312', 'simran.kaur@example.com',
        '5-night Dubai family holiday with Desert Safari, Burj Khalifa At The Top, and Marina Dhow Cruise.',
        'Dubai, UAE', '₹2,10,000', v_pkg_dubai,
        '[{"label":"Travellers","value":"3 Adults, 2 Children"},{"label":"Visa Needed","value":"Yes (5 UAE Visas)"}]'::jsonb,
        v_neha, NOW() + INTERVAL '1 day', 'whatsapp', NOW() - INTERVAL '12 hours'
    ) RETURNING id INTO v_lead_4;

    -- Lead 5: New unread Goa inquiry
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, package_id, details, assigned_to, next_follow_up_at, follow_up_channel)
    VALUES (
        'package-modal', 'new', 'hot', FALSE,
        'Vikramaditya Singh', '+91 98201 66432', 'vikram.singh@example.com',
        'Planning a 4-day friends getaway to South Goa in mid-next month. Looking for beachside resort + airport transfers.',
        'Goa', '₹60,000 – ₹80,000', v_pkg_goa,
        '[{"label":"Travellers","value":"6 Adults"},{"label":"Travel Mode","value":"Flight"}]'::jsonb,
        v_kabir, NOW() + INTERVAL '2 hours', 'call'
    ) RETURNING id INTO v_lead_5;

    -- Lead 6: Query page contacted lead
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, budget, details, assigned_to, next_follow_up_at, follow_up_channel, last_contacted_at)
    VALUES (
        'query-page', 'contacted', 'warm', TRUE,
        'Ananya Chatterjee', '+91 98300 54129', 'ananya.c@example.com',
        'Interested in a 7-day Rajasthan heritage & wildlife circuit (Jaipur, Ranthambore, Udaipur) for senior citizens.',
        'Rajasthan', '₹1,25,000',
        '[{"label":"Travellers","value":"4 Adults"},{"label":"Best Time to Call","value":"Evening 6 PM - 8 PM"}]'::jsonb,
        v_neha, NOW() + INTERVAL '4 hours', 'call', NOW() - INTERVAL '1 day'
    ) RETURNING id INTO v_lead_6;

    -- Lead 7: Newsletter subscriber
    INSERT INTO leads (source, status, priority, is_read, full_name, phone, email, message, destination, details)
    VALUES (
        'newsletter', 'new', 'cold', TRUE,
        'Siddharth Joshi', '', 'siddharth.joshi@example.com',
        'Subscribed for curated seasonal offers and international deals.',
        'Europe', '[]'::jsonb
    ) RETURNING id INTO v_lead_7;

    -- 4. Private Custom Packages (with full itinerary, highlights, real Unsplash images)
    INSERT INTO custom_packages (
        code, access_token, lead_id, base_package_id, created_by_type, created_by_admin_id,
        status, title, destination, cover_media_id, gallery, travellers, travel_dates,
        quoted_price, valid_until, personal_note, journey_preferences, package_data
    ) VALUES (
        'CP-2026-101',
        'a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90',
        v_lead_1, v_pkg_kashmir, 'admin', v_kabir,
        'accepted', 'Aarav & Meera — Private Kashmir Honeymoon', 'Kashmir', v_cover_kashmir,
        '["https://images.unsplash.com/photo-1581795669633-91ef7c9699a8?auto=format&fit=crop&w=1200&q=80","https://images.unsplash.com/photo-1595815771614-ade9d652a65d?auto=format&fit=crop&w=1200&q=80"]'::jsonb,
        '2 Adults (Honeymoon)', '14 May – 19 May 2026 (5N / 6D)',
        94500, (CURRENT_DATE + INTERVAL '14 days')::date,
        'Hi Aarav! We upgraded your Dal Lake stay to a heritage cedarwood suite houseboat and included Phase 1 & 2 Gulmarg Gondola passes with private Innova Crysta transfers.',
        '{"pace":"Relaxed","hotelCategory":"4-Star Boutique & Luxury Houseboat","foodPreference":"North Indian / Veg","occasion":"Honeymoon"}'::jsonb,
        '{
          "nights": 5, "days": 6, "defaultMode": "Flight",
          "stops": "Srinagar • Gulmarg • Pahalgam",
          "summary": "A slow-paced romantic Kashmir escape featuring candlelit shikara rides, snow-kissed Gulmarg meadows, and riverside boutique stays in Pahalgam.",
          "highlights": [
            {"id":"h1","title":"Luxury Dal Lake Houseboat","badge":"Signature Stay","description":"Private deck overlooking the Zabarwan mountains with evening kahwa service.","image":"https://images.unsplash.com/photo-1581795669633-91ef7c9699a8?auto=format&fit=crop&w=1200&q=80"},
            {"id":"h2","title":"Gulmarg Gondola Phase 1 & 2","badge":"Included Pass","description":"Pre-booked priority cable car ascent to Apharwat Peak.","image":"https://images.unsplash.com/photo-1626621341517-bbf3d9990a23?auto=format&fit=crop&w=1200&q=80"}
          ],
          "itinerary": [
            {"id":"d1","day":1,"label":"Day 1","locations":"Srinagar","title":"Arrive in Srinagar & Sunset Shikara","description":"VIP airport pickup, check-in to your luxury Dal Lake houseboat, and a private 2-hour golden-hour shikara ride.","stay":"Sukoon Heritage Houseboat","meals":"Welcome Kahwa & Dinner","isKey":true},
            {"id":"d2","day":2,"label":"Day 2","locations":"Srinagar → Gulmarg","title":"Meadows of Gold & Gondola Ride","description":"Scenic drive through pine forests to Gulmarg; ride the Gondola up to Apharwat snowfields.","stay":"The Khyber Himalayan Resort","meals":"Breakfast & Dinner","isKey":true}
          ],
          "included": [
            {"id":"i1","title":"Private Innova Crysta","detail":"Dedicated chauffeur for all 6 days including airport transfers"},
            {"id":"i2","title":"Daily Breakfast & Dinner","detail":"Handpicked Kashmiri & North Indian dining"}
          ],
          "excluded": ["Airfare", "Personal adventure gear & pony rides"]
        }'::jsonb
    ) RETURNING id INTO v_cp_1;

    INSERT INTO custom_packages (
        code, access_token, lead_id, base_package_id, created_by_type, created_by_admin_id,
        status, title, destination, cover_media_id, gallery, travellers, travel_dates,
        quoted_price, valid_until, personal_note, journey_preferences, package_data
    ) VALUES (
        'CP-2026-102',
        'f9e8d7c6b5a4938271605f4e3d2c1b0af9e8d7c6b5a4938271605f4e3d2c1b0a',
        v_lead_2, v_pkg_bali, 'admin', v_neha,
        'quoted', 'Priya & Arjun — Bali Pool Villa & Island Escape', 'Bali, Indonesia', v_cover_bali,
        '["https://images.unsplash.com/photo-1555400038-63f5ba517a47?auto=format&fit=crop&w=1200&q=80","https://images.unsplash.com/photo-1537996194471-e657df975ab4?auto=format&fit=crop&w=1200&q=80"]'::jsonb,
        '2 Adults (Anniversary)', '02 Jun – 08 Jun 2026 (6N / 7D)',
        158000, (CURRENT_DATE + INTERVAL '10 days')::date,
        'Hi Priya! As requested, we added 3 nights in an Ubud private infinity pool villa plus a private fast-boat charter to Nusa Penida with Indian vegetarian dinner options.',
        '{"pace":"Balanced","hotelCategory":"5-Star Pool Villa","foodPreference":"Vegetarian","occasion":"Anniversary"}'::jsonb,
        '{
          "nights": 6, "days": 7, "defaultMode": "Flight",
          "stops": "Ubud • Nusa Penida • Seminyak",
          "summary": "Lush rainforest pool villas in Ubud paired with dramatic Nusa Penida cliffs and sunset beach clubs in Seminyak.",
          "highlights": [
            {"id":"bh1","title":"Ubud Private Pool Villa","badge":"Anniversary Upgrade","description":"Floating breakfast and flower-bath setup included.","image":"https://images.unsplash.com/photo-1537996194471-e657df975ab4?auto=format&fit=crop&w=1200&q=80"}
          ],
          "included": [
            {"id":"bi1","title":"Private AC SUV & Driver","detail":"Full-day sightseeing in Ubud, Kintamani & Uluwatu"},
            {"id":"bi2","title":"Nusa Penida West Tour","detail":"Fast boat tickets, private car & cliffside lunch"}
          ]
        }'::jsonb
    ) RETURNING id INTO v_cp_2;

    INSERT INTO custom_packages (
        code, access_token, lead_id, base_package_id, created_by_type,
        status, title, destination, travellers, travel_dates,
        quoted_price, personal_note, journey_preferences, package_data
    ) VALUES (
        'CP-2026-103',
        '11223344556677889900aabbccddeeff11223344556677889900aabbccddeeff',
        v_lead_5, v_pkg_goa, 'user',
        'submitted', 'Custom Trip — South Goa Friends Escape', 'Goa', '6 Adults', 'Next Month (Flexible 4D/3N)',
        0, '',
        '{"pace":"Balanced","stayType":"Beach Resort","travelMode":"Flight"}'::jsonb,
        '{}'::jsonb
    ) RETURNING id INTO v_cp_3;

    -- 5. Bookings (Isolated Discounts + Offline Payments + Frozen Snapshots)
    -- Booking 1: Paid in full (Advance + Before Trip) with 10% Honeymoon Discount
    INSERT INTO bookings (
        booking_ref, lead_id, package_id, custom_package_id,
        customer_name, customer_phone, customer_email, travel_mode,
        travel_start_date, travel_end_date, adults_count, children_count, traveller_details,
        base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
        final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
        booking_status, package_snapshot, special_requests, assigned_to
    ) VALUES (
        'TY-2026-0041', v_lead_1, v_pkg_kashmir, v_cp_1,
        'Aarav Mehta', '+91 98112 45091', 'aarav.mehta@example.com', 'Flight',
        '2026-05-14', '2026-05-19', 2, 0,
        '[{"name":"Aarav Mehta","age":29},{"name":"Meera Mehta","age":27}]'::jsonb,
        94500, 'percent', 10, 9450, 'HONEYMOON10', 'Honeymoon Special 10% Off',
        85050, 85050, 0, 'paid',
        '[
          {"id":"pay-101","stage":"advance","amount":35050,"method":"upi","reference":"UPI-6128391042","receivedAt":"2026-12-20T10:15:00Z","recordedBy":"Kabir Verma","note":"Booking confirmation advance"},
          {"id":"pay-102","stage":"before_trip","amount":50000,"method":"bank_transfer","reference":"NEFT-HDFC882910","receivedAt":"2026-12-25T14:30:00Z","recordedBy":"Kabir Verma","note":"Final pre-trip balance cleared"}
        ]'::jsonb,
        'confirmed',
        '{"title":"Aarav & Meera — Private Kashmir Honeymoon","code":"CP-2026-101","nights":5,"days":6}'::jsonb,
        'Candlelight dinner setup on houseboat on Day 1.', v_kabir
    ) RETURNING id INTO v_bk_1;

    -- Booking 2: Partial Payment (Advance received, Before Trip pending) with Flat Discount
    INSERT INTO bookings (
        booking_ref, lead_id, package_id,
        customer_name, customer_phone, customer_email, travel_mode,
        travel_start_date, travel_end_date, adults_count, children_count, traveller_details,
        base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
        final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
        booking_status, package_snapshot, special_requests, assigned_to
    ) VALUES (
        'TY-2026-0042', v_lead_3, v_pkg_kerala,
        'Rohan Deshmukh', '+91 97654 31209', 'rohan.deshmukh@example.com', 'Flight',
        '2026-04-10', '2026-04-15', 4, 1,
        '[{"name":"Rohan Deshmukh","age":38},{"name":"Aditi Deshmukh","age":35},{"name":"Suresh Deshmukh","age":65},{"name":"Sunita Deshmukh","age":62},{"name":"Vivaan Deshmukh","age":7}]'::jsonb,
        108000, 'flat', 6000, 6000, 'FAMILY6K', 'Family Group Discount',
        102000, 40000, 62000, 'partial',
        '[
          {"id":"pay-201","stage":"advance","amount":40000,"method":"upi","reference":"UPI-7741209831","receivedAt":"2026-12-22T11:20:00Z","recordedBy":"Kabir Verma","note":"Advance received via GPay"}
        ]'::jsonb,
        'confirmed',
        '{"title":"Kerala Backwater Bliss","slug":"kerala-backwater-bliss","nights":5,"days":6}'::jsonb,
        'Ground-floor rooms for senior parents; Jain/mild spice meals.', v_kabir
    ) RETURNING id INTO v_bk_2;

    -- Booking 3: Partial Payment (Dubai Family)
    INSERT INTO bookings (
        booking_ref, lead_id, package_id,
        customer_name, customer_phone, customer_email, travel_mode,
        travel_start_date, travel_end_date, adults_count, children_count, traveller_details,
        base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
        final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
        booking_status, package_snapshot, special_requests, assigned_to
    ) VALUES (
        'TY-2026-0043', v_lead_4, v_pkg_dubai,
        'Simran Kaur', '+91 99104 88312', 'simran.kaur@example.com', 'Flight',
        '2026-03-18', '2026-03-23', 3, 2,
        '[{"name":"Simran Kaur","age":36},{"name":"Harpreet Singh","age":39},{"name":"Gurmeet Kaur","age":60},{"name":"Aryan Singh","age":10},{"name":"Myra Kaur","age":6}]'::jsonb,
        215000, 'flat', 5000, 5000, 'EARLYBIRD', 'Early Bird Dubai Offer',
        210000, 100000, 110000, 'partial',
        '[
          {"id":"pay-301","stage":"advance","amount":60000,"method":"bank_transfer","reference":"IMPS-ICICI99102","receivedAt":"2026-12-19T16:00:00Z","recordedBy":"Neha Kapoor","note":"Initial advance for flights & visa"},
          {"id":"pay-302","stage":"before_trip","amount":40000,"method":"cash","reference":"REC-TY-089","receivedAt":"2026-12-26T12:10:00Z","recordedBy":"Neha Kapoor","note":"Second installment collected in office"}
        ]'::jsonb,
        'in_progress',
        '{"title":"Dubai City Glow","slug":"dubai-city-glow","nights":5,"days":6}'::jsonb,
        'Connecting rooms at Downtown hotel; 5 UAE tourist visas in process.', v_neha
    ) RETURNING id INTO v_bk_3;

    -- Booking 4: Completed Past Trip (After-trip settlement recorded)
    INSERT INTO bookings (
        booking_ref, lead_id, package_id,
        customer_name, customer_phone, customer_email, travel_mode,
        travel_start_date, travel_end_date, adults_count, children_count, traveller_details,
        base_amount, discount_type, discount_value, discount_amount, discount_code, discount_reason,
        final_amount, collected_amount, remaining_amount, payment_status, payment_entries,
        booking_status, package_snapshot, special_requests, assigned_to
    ) VALUES (
        'TY-2026-0039', v_lead_3, v_pkg_goa,
        'Rohan Deshmukh', '+91 97654 31209', 'rohan.deshmukh@example.com', 'Train',
        '2026-11-10', '2026-11-13', 2, 0,
        '[{"name":"Rohan Deshmukh","age":38},{"name":"Aditi Deshmukh","age":35}]'::jsonb,
        36000, 'none', 0, 0, '', '',
        36000, 36000, 0, 'paid',
        '[
          {"id":"pay-401","stage":"advance","amount":15000,"method":"upi","reference":"UPI-44109231","receivedAt":"2026-10-25T09:30:00Z","recordedBy":"Kabir Verma","note":"Advance"},
          {"id":"pay-402","stage":"before_trip","amount":15000,"method":"upi","reference":"UPI-44882109","receivedAt":"2026-11-05T15:00:00Z","recordedBy":"Kabir Verma","note":"Pre-trip"},
          {"id":"pay-403","stage":"after_trip","amount":6000,"method":"cash","reference":"REC-TY-055","receivedAt":"2026-11-14T18:00:00Z","recordedBy":"Kabir Verma","note":"Post-trip cab extension settled"}
        ]'::jsonb,
        'completed',
        '{"title":"Goa Beach Escape","slug":"goa-beach-escape","nights":3,"days":4}'::jsonb,
        'Late checkout requested.', v_kabir
    ) RETURNING id INTO v_bk_4;

    -- 6. Follow-Up Queue (Pending Due Today, Upcoming, and Completed History)
    INSERT INTO follow_ups (lead_id, assigned_to, channel, status, scheduled_at, note)
    VALUES
        (v_lead_5, v_kabir, 'call', 'pending', NOW() + INTERVAL '2 hours', 'New hot Goa group inquiry — call to confirm flight dates & resort tier.'),
        (v_lead_2, v_neha, 'call', 'pending', NOW() + INTERVAL '3 hours', 'Follow up on Bali CP-2026-102 quote sent yesterday evening.'),
        (v_lead_6, v_neha, 'call', 'pending', NOW() + INTERVAL '4 hours', 'Call Ananya between 6 PM - 8 PM regarding Rajasthan senior-friendly itinerary.');

    INSERT INTO follow_ups (booking_id, assigned_to, channel, status, scheduled_at, note)
    VALUES
        (v_bk_2, v_kabir, 'call', 'pending', NOW() + INTERVAL '5 days', 'Collect ₹62,000 before-trip balance for Kerala family booking TY-2026-0042.'),
        (v_bk_3, v_neha, 'whatsapp', 'pending', NOW() + INTERVAL '1 day', 'Share approved UAE visa PDFs & collect remaining ₹1,10,000 before departure.');

    INSERT INTO follow_ups (lead_id, assigned_to, channel, status, scheduled_at, completed_at, outcome, note)
    VALUES
        (v_lead_1, v_kabir, 'whatsapp', 'completed', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days', 'confirmed', 'Customer approved CP-2026-101 and transferred advance via UPI.'),
        (v_lead_2, v_neha, 'email', 'completed', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day', 'quote_sent', 'Sent private proposal link for Bali Pool Villa itinerary.');

END $$;

COMMIT;
