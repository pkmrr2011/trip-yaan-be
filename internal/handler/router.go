package handler

import (
	"log/slog"
	"time"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"

	"github.com/pkmrr2011/tripyaan-backend/internal/auth"
	"github.com/pkmrr2011/tripyaan-backend/internal/cache"
	"github.com/pkmrr2011/tripyaan-backend/internal/config"
	"github.com/pkmrr2011/tripyaan-backend/internal/middleware"
)

type Handlers struct {
	Public        *PublicHandler
	Auth          *AuthHandler
	User          *UserHandler
	Media         *MediaHandler
	Banner        *BannerHandler
	Category      *CategoryHandler
	Location      *LocationHandler
	Package       *PackageHandler
	Bundle        *BundleHandler
	Config        *ConfigHandler
	Lead          *LeadHandler
	CustomPackage *CustomPackageHandler
	Booking       *BookingHandler
	FollowUp      *FollowUpHandler
	Metrics       *MetricsHandler
}

func NewRouter(
	cfg *config.Config,
	log *slog.Logger,
	redisCache *cache.RedisCache,
	jwtMgr *auth.JWTManager,
	h Handlers,
) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	if len(cfg.TrustedProxies) > 0 {
		_ = r.SetTrustedProxies(cfg.TrustedProxies)
	} else {
		_ = r.SetTrustedProxies(nil)
	}

	r.Use(
		gin.Recovery(),
		middleware.RequestLogger(log),
		middleware.SecurityHeaders(cfg.IsProduction()),
		middleware.CORS(cfg.CORSOrigins),
		middleware.MaxBodyBytes(1<<20), // 1 MB JSON body cap
		gzip.Gzip(gzip.DefaultCompression),
	)

	v1 := r.Group("/api/v1")
	v1.GET("/health", h.Public.Health)

	// Public routes (no login; rate limited)
	public := v1.Group("/public")
	public.Use(middleware.RateLimit(redisCache, "pub", 120, time.Minute))
	{
		public.GET("/homepage", h.Public.GetHomepage)
		public.GET("/packages", h.Public.ListPackages)
		public.GET("/packages/:slug", h.Public.GetPackageBySlug)
		public.GET("/categories", h.Public.ListCategories)
		public.GET("/locations", h.Public.ListLocations)
		public.GET("/bundles", h.Public.ListBundles)
		public.GET("/bundles/:slug", h.Public.GetBundleBySlug)
		public.GET("/wizard", h.Public.GetConfig("wizard"))
		public.GET("/settings", h.Public.GetConfig("settings"))
		public.GET("/proposals/:token", h.Public.GetPrivateProposal)
		public.POST("/leads", middleware.RateLimit(redisCache, "leads", 10, 10*time.Minute), h.Public.SubmitLead)
	}

	// Admin Auth
	adminAuth := v1.Group("/admin/auth")
	{
		adminAuth.POST("/login", middleware.RateLimit(redisCache, "login", 5, 15*time.Minute), h.Auth.Login)
		adminAuth.POST("/refresh", h.Auth.Refresh)
		adminAuth.POST("/logout", h.Auth.Logout)
		adminAuth.GET("/me", middleware.RequireAdmin(jwtMgr, redisCache), h.Auth.Me)
	}

	// Admin Staff Management & Metrics (Super Admin only)
	if h.User != nil {
		users := v1.Group("/admin/users")
		users.Use(middleware.RequireAdmin(jwtMgr, redisCache, "admin"))
		{
			users.GET("", h.User.List)
			users.POST("", h.User.Create)
			users.PUT("/:id", h.User.Update)
		}
	}
	if h.Metrics != nil {
		v1.GET("/admin/metrics", middleware.RequireAdmin(jwtMgr, redisCache, "admin"), h.Metrics.Get)
	}

	// Admin Content, Media & Banners (admin + editor)
	content := v1.Group("/admin")
	content.Use(middleware.RequireAdmin(jwtMgr, redisCache, "admin", "editor"))
	{
		content.POST("/media/presign", h.Media.Presign)
		content.POST("/media", h.Media.Create)
		content.GET("/media", h.Media.List)
		content.DELETE("/media/:id", h.Media.Delete)

		content.GET("/banners", h.Banner.List)
		content.POST("/banners", h.Banner.Upsert)
		content.PUT("/banners/:id", h.Banner.Upsert)
		content.DELETE("/banners/:id", h.Banner.Delete)

		content.GET("/categories", h.Category.List)
		content.POST("/categories", h.Category.Upsert)
		content.PUT("/categories/:id", h.Category.Upsert)
		content.DELETE("/categories/:id", h.Category.Delete)

		content.GET("/locations", h.Location.List)
		content.POST("/locations", h.Location.Upsert)
		content.PUT("/locations/:id", h.Location.Upsert)
		content.DELETE("/locations/:id", h.Location.Delete)

		content.GET("/packages", h.Package.List)
		content.GET("/packages/:id", h.Package.Get)
		content.POST("/packages", h.Package.Upsert)
		content.PUT("/packages/:id", h.Package.Upsert)
		content.DELETE("/packages/:id", h.Package.Delete)

		content.GET("/bundles", h.Bundle.List)
		content.POST("/bundles", h.Bundle.Upsert)
		content.PUT("/bundles/:id", h.Bundle.Upsert)
		content.DELETE("/bundles/:id", h.Bundle.Delete)

		content.GET("/configs/:key", h.Config.Get)
		content.PUT("/configs/:key", h.Config.Upsert)
	}

	// Admin CRM, Follow-ups, Custom Packages & Offline Bookings (admin + planner)
	crm := v1.Group("/admin")
	crm.Use(middleware.RequireAdmin(jwtMgr, redisCache, "admin", "planner"))
	{
		crm.GET("/leads", h.Lead.List)
		crm.GET("/leads/:id", h.Lead.Get)
		crm.PUT("/leads/:id", h.Lead.Update)

		crm.GET("/custom-packages", h.CustomPackage.List)
		crm.GET("/custom-packages/:id", h.CustomPackage.Get)
		crm.POST("/custom-packages", h.CustomPackage.Create)
		crm.PUT("/custom-packages/:id", h.CustomPackage.Update)

		crm.GET("/bookings", h.Booking.List)
		crm.GET("/bookings/:id", h.Booking.Get)
		crm.POST("/bookings", h.Booking.Create)
		crm.PUT("/bookings/:id", h.Booking.Update)
		crm.POST("/bookings/:id/payments", h.Booking.RecordOfflinePayment)

		crm.GET("/follow-ups/queue", h.FollowUp.Queue)
		crm.POST("/follow-ups", h.FollowUp.Create)
		crm.POST("/follow-ups/:id/complete", h.FollowUp.Complete)
	}

	return r
}
