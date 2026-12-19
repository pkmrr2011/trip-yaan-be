# Frontend Integration Guide (Next.js → TripYaan Go API)

This guide explains how to connect the `tripyaan` Next.js frontend to the Go + Gin backend.

---

## 1. Environment Setup (Next.js)
Add to your Next.js `.env.local`:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```
*(In production, e.g., `https://api.tripyaan.com/api/v1`.)*

All `fetch()` calls from the browser to Admin endpoints **must** include `credentials: "include"` so the `HttpOnly` auth cookies (`ty_access`, `ty_refresh`) are sent automatically.

---

## 2. Admin Authentication Flow
1. **Login (`/admin/login`):**
   - `POST /api/v1/admin/auth/login` with `{ email, password }` and `credentials: "include"`.
   - Backend sets `ty_access` (15 min) and `ty_refresh` (7 days) cookies.
2. **Session Check:**
   - Call `GET /api/v1/admin/auth/me` on `/admin` layout mount.
3. **Auto-Refresh on `401`:**
   - When any Admin API call returns `401`, call `POST /api/v1/admin/auth/refresh` (`credentials: "include"`), then retry the original request once. If refresh fails, redirect to `/admin/login`.

---

## 3. Admin Banner & Media Upload Flow (S3 Presigned URLs)
Every banner and image in Admin uses a 3-step direct-to-S3 upload so large images never pass through the Go server:

1. **Request Presigned URL:**
   - `POST /api/v1/admin/media/presign` with `{ folder: "banners", filename, mimeType, fileSize }`.
   - Receive `{ uploadUrl, storageKey, publicUrl }`.
2. **Upload Directly to S3:**
   - `PUT <uploadUrl>` with raw `File` body and `Content-Type: <mimeType>` header (no cookies/auth header).
3. **Register in Media Library:**
   - `POST /api/v1/admin/media` with `{ name, kind: "upload", storageKey, publicUrl, mimeType, fileSizeBytes, tags }`.
   - Receive `{ id }` (`mediaId`).
4. **Assign to Banner:**
   - `POST /api/v1/admin/banners` (or `PUT /api/v1/admin/banners/:id`) with `desktopMediaId: id` (and optional `mobileMediaId`).
   - Backend automatically invalidates Redis homepage cache.

---

## 4. Public Website Integration
- **Homepage (`/` and `/international`):**
  - Fetch `GET /api/v1/public/homepage?market=national` (or `international`) in Server Components or client hooks.
  - Render banners from `data.banners` grouped by `placement` (`hero`, `spotlight`, `build_trip`, `why_us`, `offer_strip`).
- **Packages & Multi-Category Filtering:**
  - Fetch `GET /api/v1/public/packages?market=domestic&categoryId=<uuid>&locationId=<uuid>&q=<search>`.
  - Fetch full trip details from `GET /api/v1/public/packages/:slug`.

---

## 5. Customize Wizard & Private Proposal Flow
1. Load wizard options from `GET /api/v1/public/wizard`.
2. When user finishes Step 5 (`/customize/details`), call `POST /api/v1/public/leads` with:
   - `source: "customize-wizard"`
   - `createCustomPackage: true`
   - `journeyPreferences`: entire `CustomizeState` object
3. Backend returns `{ lead, customPackage }`.
4. Redirect or show the user their private link: `/proposal/${customPackage.accessToken}`, which loads `GET /api/v1/public/proposals/${token}`.

---

## 6. CRM Follow-Ups & Offline Bookings (Admin)
- **Daily Callback Queue:** `GET /api/v1/admin/follow-ups/queue?dueOnly=true&status=pending`
- **Schedule Next Call:** `POST /api/v1/admin/follow-ups` (automatically updates `leads.nextFollowUpAt`)
- **Log Call Outcome:** `POST /api/v1/admin/follow-ups/:id/complete` (automatically updates `leads.lastContactedAt`)
- **Create Booking with Discount:** `POST /api/v1/admin/bookings` (freezes `packageSnapshot`, isolates discount from `packages`, marks lead `booked` and custom package `accepted`)
- **Record Offline Payment (`advance` / `before_trip` / `after_trip`):** `POST /api/v1/admin/bookings/:id/payments` (recalculates `collectedAmount`, `remainingAmount`, and `paymentStatus`)
