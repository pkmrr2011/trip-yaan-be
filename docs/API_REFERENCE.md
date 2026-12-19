# TripYaan API Reference (`/api/v1`)

**Base URL:** `http://localhost:8080/api/v1` (or your production API domain)

## Standard Headers & Conventions
- **Request Content-Type:** `application/json`
- **Admin Authentication:** Either `Cookie: ty_access=<jwt>; ty_refresh=<jwt>` (automatically set on login) **or** `Authorization: Bearer <access_token>`
- **Success Envelope:** `{ "data": <payload> }`
- **Error Envelope:** `{ "error": "<message>" }`
- **Common Error Codes:** `400` Validation / Bad Input, `401` Unauthorized, `403` Insufficient Role, `404` Not Found, `409` Duplicate Unique Field, `429` Rate Limit Exceeded, `500` Internal Error.

---

## 1. Health

### `GET /health`
Checks PostgreSQL and Redis connectivity.
- **Response `200`:**
```json
{
  "status": "ok",
  "postgres": "up",
  "redis": "up"
}
```

---

## 2. Public Endpoints *(No Login Required, Rate Limit: 120 req/min)*

### `GET /public/homepage?market=national|international`
Returns active banners, visible categories, visible locations, published bundles, and homepage layout config.
- **Response `200`:**
```json
{
  "data": {
    "market": "national",
    "banners": [
      {
        "id": "uuid",
        "placement": "hero",
        "market": "national",
        "eyebrow": "CURATED JOURNEYS",
        "title": "Explore India",
        "subtitle": "Handcrafted trips",
        "ctaLabel": "Explore",
        "ctaHref": "/locations",
        "desktopMediaId": "uuid",
        "desktopImageUrl": "https://cdn.../hero.webp",
        "mobileMediaId": null,
        "mobileImageUrl": null,
        "sortOrder": 0,
        "isActive": true
      }
    ],
    "categories": [],
    "locations": [],
    "bundles": [],
    "config": {}
  }
}
```

### `GET /public/packages`
Lists published packages (lightweight card payload).
- **Query Params:** `market` (`domestic`|`international`), `locationId` (`uuid`), `categoryId` (`uuid`), `q` (search), `limit` (default `20`, max `50`), `offset` (default `0`).
- **Response `200`:** `{ "data": [ { "id": "uuid", "slug": "...", "title": "...", "categoryIds": ["uuid"], "originalPrice": 24999, "modes": [...] } ] }`

### `GET /public/packages/:slug`
Returns full published package detail including `gallery`, `highlights`, `route`, `itinerary`, `included`, `excluded`.
- **Response `200`:** `{ "data": { ... } }`
- **Response `404`:** `{ "error": "resource not found" }`

### `GET /public/categories`
Lists visible categories.
- **Response `200`:** `{ "data": [ { "id": "uuid", "slug": "mountains", "name": "Mountains", "title": "...", "imageUrl": "..." } ] }`

### `GET /public/locations?market=domestic|international`
Lists visible destinations.
- **Response `200`:** `{ "data": [ { "id": "uuid", "slug": "goa", "name": "Goa", "region": "West India", "country": "India", "startingPrice": 12999, "imageUrl": "..." } ] }`

### `GET /public/bundles?placement=national|international`
Lists published bundles.
- **Response `200`:** `{ "data": [ { "id": "uuid", "slug": "...", "name": "...", "packageIds": ["uuid"], "addOns": [] } ] }`

### `GET /public/bundles/:slug`
Returns a single published bundle.

### `GET /public/wizard` & `GET /public/settings`
Returns `site_configs` for `"wizard"` and `"settings"`.

### `GET /public/proposals/:token`
Fetches a **private** custom package by its 64-char `accessToken`.
- **Response `200`:** `{ "data": { "id": "uuid", "code": "CP-2026-a1b2c3", "title": "...", "quotedPrice": 45000, "journeyPreferences": {}, "packageData": {} } }`

### `POST /public/leads` *(Rate Limit: 10 req / 10 min)*
Captures a lead (and optionally creates a private custom package). At least `phone` or `email` is required (`email` required for `newsletter`).
- **Request Body:**
```json
{
  "source": "customize-wizard",
  "fullName": "Rohan Sharma",
  "phone": "+91 9876543210",
  "email": "rohan@example.com",
  "destination": "Kashmir",
  "budget": "25k-40k",
  "packageId": null,
  "message": "Need honeymoon decor",
  "details": [{ "label": "Pace", "value": "Balanced" }],
  "createCustomPackage": true,
  "customTitle": "Rohan's Kashmir Honeymoon",
  "travellers": "2 Adults",
  "travelDates": "12 May - 18 May",
  "journeyPreferences": { "adults": 2, "pace": "balanced" }
}
```
- **Response `201`:**
```json
{
  "data": {
    "lead": { "id": "uuid", "status": "new", "fullName": "Rohan Sharma" },
    "customPackage": {
      "id": "uuid",
      "code": "CP-2026-1a2b3c",
      "accessToken": "64-hex-chars",
      "status": "submitted"
    }
  }
}
```

---

## 3. Admin Authentication

### `POST /admin/auth/login` *(Rate Limit: 5 req / 15 min)*
- **Request Body:** `{ "email": "admin@tripyaan.com", "password": "ChangeMe123!" }`
- **Response `200`:** Sets `ty_access` and `ty_refresh` `HttpOnly` cookies and returns `{ "data": { "user": { "id": "uuid", "email": "...", "name": "...", "role": "admin" } } }`.

### `POST /admin/auth/refresh`
Uses `ty_refresh` cookie, revokes old refresh token, and issues fresh cookies.

### `POST /admin/auth/logout`
Revokes active tokens in Redis and clears cookies.

### `GET /admin/auth/me` *(Auth Required)*
Returns the currently signed-in admin user.

---

## 4. Admin Content, Media & Banners *(Roles: `admin`, `editor`)*

### Media Library
- **`POST /admin/media/presign`**
  - Body: `{ "folder": "banners", "filename": "hero.webp", "mimeType": "image/webp", "fileSize": 245000 }`
  - Response `200`: `{ "data": { "uploadUrl": "https://s3...", "storageKey": "banners/2026/12/...", "publicUrl": "https://cdn.../banners/...", "expiresIn": 300 } }`
- **`POST /admin/media`**
  - Body: `{ "name": "Hero Banner", "kind": "upload", "storageKey": "...", "publicUrl": "https://cdn...", "mimeType": "image/webp", "fileSizeBytes": 245000, "tags": ["hero", "banner"] }`
  - Response `201`: `{ "data": { "id": "uuid", ... } }`
- **`GET /admin/media?tag=&limit=40&offset=0`**
- **`DELETE /admin/media/:id`** (deletes DB row + S3 object)

### Banners
- **`GET /admin/banners?market=`**
- **`POST /admin/banners`** / **`PUT /admin/banners/:id`**
  - Body:
```json
{
  "placement": "hero",
  "market": "national",
  "eyebrow": "SLOW TRAVEL",
  "title": "Journeys Worth Remembering",
  "subtitle": "Handpicked stays and routes",
  "ctaLabel": "Explore Trips",
  "ctaHref": "/locations",
  "desktopMediaId": "uuid",
  "mobileMediaId": "uuid",
  "sortOrder": 0,
  "isActive": true
}
```
- **`DELETE /admin/banners/:id`**

### Categories, Locations, Packages, Bundles & Configs
- **Categories:** `GET /admin/categories`, `POST /admin/categories`, `PUT /admin/categories/:id`, `DELETE /admin/categories/:id`
  - Body: `{ "slug": "mountains", "name": "Mountains", "title": "Mountain Escapes", "description": "...", "mediaId": "uuid", "isVisible": true, "sortOrder": 1 }`
- **Locations:** `GET /admin/locations?market=`, `POST /admin/locations`, `PUT /admin/locations/:id`, `DELETE /admin/locations/:id`
  - Body: `{ "slug": "kashmir", "name": "Kashmir", "region": "North India", "country": "India", "market": "domestic", "mediaId": "uuid", "startingPrice": 18999, "tagline": "...", "isVisible": true, "sortOrder": 1 }`
- **Packages:** `GET /admin/packages`, `GET /admin/packages/:id`, `POST /admin/packages`, `PUT /admin/packages/:id`, `DELETE /admin/packages/:id`
  - Body: `{ "slug": "kashmir-valley", "tripCode": "TY-KAS-01", "status": "published", "market": "domestic", "title": "Kashmir Valley", "locationId": "uuid", "categoryIds": ["uuid"], "nights": 5, "days": 6, "stops": "Srinagar • Gulmarg", "summary": "...", "coverMediaId": "uuid", "gallery": [], "originalPrice": 28000, "defaultMode": "Flight", "modes": [{"mode":"Flight","price":24999,"available":true}], "styleTags": ["Honeymoon"], "metaNotes": {}, "highlights": [], "route": [], "itinerary": [], "included": [], "excluded": [] }`
- **Bundles:** `GET /admin/bundles`, `POST /admin/bundles`, `PUT /admin/bundles/:id`, `DELETE /admin/bundles/:id`
  - Body: `{ "slug": "summer-combo", "status": "published", "name": "Summer Combo", "tagline": "...", "description": "...", "coverMediaId": "uuid", "packageIds": ["uuid"], "addOns": [], "discountType": "percent", "discountValue": 10, "homepagePlacement": "national", "showInOffers": true }`
- **Configs:** `GET /admin/configs/:key`, `PUT /admin/configs/:key` (`settings`, `homepage_national`, `homepage_international`, `wizard`)
  - Body: `{ "value": { ... } }`

---

## 5. Admin CRM, Follow-Ups, Custom Packages & Offline Bookings *(Roles: `admin`, `planner`)*

### Leads
- **`GET /admin/leads?status=&assignedTo=&limit=50&offset=0`**
- **`GET /admin/leads/:id`**
- **`PUT /admin/leads/:id`** (partial update)
  - Body: `{ "status": "contacted", "priority": "hot", "isRead": true, "assignedTo": "uuid", "lostReason": null }`

### Custom Packages (Private)
- **`GET /admin/custom-packages?leadId=&limit=50&offset=0`**
- **`GET /admin/custom-packages/:id`**
- **`POST /admin/custom-packages`**
  - Body: `{ "leadId": "uuid", "basePackageId": "uuid", "status": "quoted", "title": "Custom Kashmir", "destination": "Kashmir", "coverMediaId": "uuid", "travellers": "2 Adults", "travelDates": "May 2026", "quotedPrice": 42000, "validUntil": "2026-05-01", "personalNote": "...", "journeyPreferences": {}, "packageData": {} }`
- **`PUT /admin/custom-packages/:id`** (partial update)

### Bookings (Isolated Discounts & Offline Payments)
- **`GET /admin/bookings?bookingStatus=&paymentStatus=&limit=50&offset=0`**
- **`GET /admin/bookings/:id`**
- **`POST /admin/bookings`** *(automatically sets lead `status='booked'` and custom package `status='accepted'`)*
  - Body:
```json
{
  "leadId": "uuid",
  "packageId": "uuid",
  "customPackageId": null,
  "customerName": "Rohan Sharma",
  "customerPhone": "+91 9876543210",
  "customerEmail": "rohan@example.com",
  "travelMode": "Flight",
  "travelStartDate": "2026-05-12",
  "travelEndDate": "2026-05-18",
  "adultsCount": 2,
  "childrenCount": 0,
  "baseAmount": 50000,
  "discountType": "flat",
  "discountValue": 5000,
  "discountCode": "EARLY5K",
  "discountReason": "Early bird discount",
  "specialRequests": "Window seats"
}
```
- **`PUT /admin/bookings/:id`** (partial update: `bookingStatus`, `discountType`, `discountValue`, `discountCode`, `discountReason`, `specialRequests`, `assignedTo`)
- **`POST /admin/bookings/:id/payments`** *(records offline payment & updates `collectedAmount`, `remainingAmount`, `paymentStatus`)*
  - Body: `{ "stage": "advance", "amount": 15000, "method": "upi", "reference": "UTR123456", "note": "Advance received" }` (`stage`: `advance` | `before_trip` | `after_trip`; `method`: `upi` | `bank_transfer` | `cash`)

### Follow-Ups (Daily Call Queue)
- **`GET /admin/follow-ups/queue?assignedTo=&status=pending&dueOnly=true&limit=50`**
- **`POST /admin/follow-ups`** *(updates `leads.next_follow_up_at` & `follow_up_channel`)*
  - Body: `{ "leadId": "uuid", "bookingId": null, "assignedTo": "uuid", "channel": "call", "scheduledAt": "2026-12-20T11:00:00Z", "note": "Call to confirm hotel choice" }`
- **`POST /admin/follow-ups/:id/complete`** *(updates `leads.last_contacted_at`)*
  - Body: `{ "outcome": "callback_requested", "note": "Asked to call tomorrow 4 PM" }`

---

## 6. Super Admin Only *(Role: `admin`)*
- **`GET /admin/users`**, **`POST /admin/users`**, **`PUT /admin/users/:id`**
- **`GET /admin/metrics`** (runtime goroutines, memory, `pgxpool`, Redis pool stats)
