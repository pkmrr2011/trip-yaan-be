-- Add more travel categories covering both National (Domestic) & International markets
BEGIN;

-- 1. Media assets for new categories (real Unsplash images)
INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Category Luxury Escapes', 'url', 'https://images.unsplash.com/photo-1542314831-068cd1dbfeeb?auto=format&fit=crop&w=1600&q=80', ARRAY['category','luxury']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1542314831-068cd1dbfeeb?auto=format&fit=crop&w=1600&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Category Family Holidays', 'url', 'https://images.unsplash.com/photo-1511895426328-dc8714191300?auto=format&fit=crop&w=1600&q=80', ARRAY['category','family']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1511895426328-dc8714191300?auto=format&fit=crop&w=1600&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Category Wellness & Spa', 'url', 'https://images.unsplash.com/photo-1540555700478-4be289fbecef?auto=format&fit=crop&w=1600&q=80', ARRAY['category','wellness']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1540555700478-4be289fbecef?auto=format&fit=crop&w=1600&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Category Islands & Cruises', 'url', 'https://images.unsplash.com/photo-1505881502353-a1986add3762?auto=format&fit=crop&w=1600&q=80', ARRAY['category','islands']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1505881502353-a1986add3762?auto=format&fit=crop&w=1600&q=80');

INSERT INTO media_assets (name, kind, public_url, tags)
SELECT 'Category City Breaks', 'url', 'https://images.unsplash.com/photo-1477959858617-67f85cf4f1df?auto=format&fit=crop&w=1600&q=80', ARRAY['category','city']
WHERE NOT EXISTS (SELECT 1 FROM media_assets WHERE public_url = 'https://images.unsplash.com/photo-1477959858617-67f85cf4f1df?auto=format&fit=crop&w=1600&q=80');

-- 2. Insert 5 new categories
INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
SELECT 'luxury', 'Luxury', 'Luxury Escapes', 'Private pool villas, heritage palaces, and five-star comfort across India and abroad.',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1542314831-068cd1dbfeeb%' LIMIT 1), TRUE, 8
ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, media_id = EXCLUDED.media_id, sort_order = EXCLUDED.sort_order;

INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
SELECT 'family', 'Family', 'Family Holidays', 'Kid-friendly resorts, easy pacing, and memorable experiences for every generation.',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1511895426328-dc8714191300%' LIMIT 1), TRUE, 9
ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, media_id = EXCLUDED.media_id, sort_order = EXCLUDED.sort_order;

INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
SELECT 'wellness-spa', 'Wellness & Spa', 'Wellness & Retreats', 'Ayurveda, yoga sanctuaries, and restorative mountain or coastal stays.',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1540555700478-4be289fbecef%' LIMIT 1), TRUE, 10
ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, media_id = EXCLUDED.media_id, sort_order = EXCLUDED.sort_order;

INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
SELECT 'islands-cruises', 'Islands & Cruises', 'Islands & Cruises', 'Turquoise lagoons, island hopping, and ocean-view stays from Andaman to Maldives.',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1505881502353-a1986add3762%' LIMIT 1), TRUE, 11
ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, media_id = EXCLUDED.media_id, sort_order = EXCLUDED.sort_order;

INSERT INTO categories (slug, name, title, description, media_id, is_visible, sort_order)
SELECT 'city-breaks', 'City Breaks', 'City & Culture', 'Iconic skylines, night markets, museums, and culinary walks across top cities.',
       (SELECT id FROM media_assets WHERE public_url LIKE '%photo-1477959858617-67f85cf4f1df%' LIMIT 1), TRUE, 12
ON CONFLICT (slug) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, media_id = EXCLUDED.media_id, sort_order = EXCLUDED.sort_order;

-- 3. Connect both Domestic (National) & International packages to each new category
DO $$
DECLARE
    c_lux UUID;
    c_fam UUID;
    c_wel UUID;
    c_isl UUID;
    c_cit UUID;
BEGIN
    SELECT id INTO c_lux FROM categories WHERE slug = 'luxury';
    SELECT id INTO c_fam FROM categories WHERE slug = 'family';
    SELECT id INTO c_wel FROM categories WHERE slug = 'wellness-spa';
    SELECT id INTO c_isl FROM categories WHERE slug = 'islands-cruises';
    SELECT id INTO c_cit FROM categories WHERE slug = 'city-breaks';

    -- Luxury: Domestic (Kashmir, Kerala) + International (Maldives, Bali, Dubai)
    UPDATE packages SET category_ids = array_append(category_ids, c_lux)
    WHERE slug IN ('kashmir-valley-in-bloom', 'kerala-backwater-bliss', 'maldives-lagoon-stay', 'bali-soul-circuit', 'dubai-city-glow')
      AND NOT (c_lux = ANY(category_ids));

    -- Family: Domestic (Goa, Kerala, Manali, Jaipur) + International (Dubai, Bali)
    UPDATE packages SET category_ids = array_append(category_ids, c_fam)
    WHERE slug IN ('goa-beach-escape', 'kerala-backwater-bliss', 'manali-mountain-retreat', 'dubai-city-glow', 'bali-soul-circuit')
      AND NOT (c_fam = ANY(category_ids));

    -- Wellness & Spa: Domestic (Kerala, Rishikesh/Manali) + International (Bali)
    UPDATE packages SET category_ids = array_append(category_ids, c_wel)
    WHERE slug IN ('kerala-backwater-bliss', 'manali-mountain-retreat', 'bali-soul-circuit', 'maldives-lagoon-stay')
      AND NOT (c_wel = ANY(category_ids));

    -- Islands & Cruises: Domestic (Andaman, Goa) + International (Maldives, Bali)
    UPDATE packages SET category_ids = array_append(category_ids, c_isl)
    WHERE slug IN ('andaman-coral-escape', 'goa-beach-escape', 'maldives-lagoon-stay', 'bali-soul-circuit')
      AND NOT (c_isl = ANY(category_ids));

    -- City Breaks: Domestic (Jaipur, Goa) + International (Dubai, Paris, Singapore)
    UPDATE packages SET category_ids = array_append(category_ids, c_cit)
    WHERE slug IN ('jaipur-royal-trail', 'dubai-city-glow', 'paris-art-and-cafes', 'singapore-city-lights')
      AND NOT (c_cit = ANY(category_ids));
END $$;

COMMIT;
