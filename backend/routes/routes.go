package routes

import (
	"github.com/AustinGallegos/Parimutuel/backend/db"
	"github.com/AustinGallegos/Parimutuel/backend/email"
	"github.com/AustinGallegos/Parimutuel/backend/middleware"
	"github.com/AustinGallegos/Parimutuel/backend/realtime"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, store *db.Store, sender email.Sender, frontendURL, baseURL, emailLogoURL string, notifier realtime.Subscriber, cookieCfg CookieConfig) {
	queries := store.Queries
	csrf := middleware.CSRF(queries)
	admin := middleware.Admin(queries)
	adminAutomation := middleware.AdminAutomation()

	r.GET("/health", func(c *gin.Context) { Health(c) })
	r.POST("/signup", func(c *gin.Context) { Signup(c, queries, sender, baseURL, emailLogoURL) })
	r.POST("/login", func(c *gin.Context) { Login(c, queries, cookieCfg) })
	r.POST("/forgot-password", func(c *gin.Context) { ForgotPassword(c, queries, sender, frontendURL, emailLogoURL) })
	r.GET("/reset-password", func(c *gin.Context) { VerifyResetToken(c, queries) })
	r.POST("/reset-password", func(c *gin.Context) { ResetPassword(c, queries) })
	r.GET("/verify", func(c *gin.Context) { VerifyEmail(c, queries, frontendURL, cookieCfg) })
	r.POST("/logout", csrf, func(c *gin.Context) { Logout(c, queries, cookieCfg) })
	r.POST("/change-password", csrf, func(c *gin.Context) { ChangePassword(c, queries, cookieCfg) })
	r.POST("/change-username", csrf, func(c *gin.Context) { ChangeUsername(c, queries) })
	r.POST("/bet", csrf, func(c *gin.Context) { PlaceBet(c, store) })
	r.GET("/reward", func(c *gin.Context) { RewardStatus(c, queries) })
	r.POST("/reward", csrf, func(c *gin.Context) { Reward(c, queries) })
	r.POST("/create-checkout-session", csrf, func(c *gin.Context) { CreateCheckoutSession(c, queries, frontendURL) })
	r.POST("/webhook", func(c *gin.Context) { StripeWebhook(c, store) })
	r.GET("/pool", func(c *gin.Context) { PoolStream(c, queries, notifier) })
	r.GET("/session", func(c *gin.Context) { SessionStatus(c, queries) })
	r.GET("/profile", func(c *gin.Context) { Profile(c, queries) })
	r.GET("/ledger", func(c *gin.Context) { Ledger(c, queries) })
	r.GET("/top-balances", func(c *gin.Context) { TopBalances(c, queries) })
	r.GET("/top-wins", func(c *gin.Context) { TopWins(c, queries) })
	r.GET("/top-sport-earners", func(c *gin.Context) { TopSportEarners(c, queries) })
	r.GET("/top-sport-wins", func(c *gin.Context) { TopSportWins(c, queries) })
	r.GET("/mybets", func(c *gin.Context) { MyBets(c, queries, notifier) })
	r.GET("/notifications", func(c *gin.Context) { Notifications(c, queries, notifier) })
	r.GET("/active-bet-events", func(c *gin.Context) { ActiveBetEvents(c, queries) })
	r.GET("/previous-bet-events", func(c *gin.Context) { PreviousBetEvents(c, queries) })
	r.GET("/upcoming-events", func(c *gin.Context) { UpcomingEvents(c, queries) })
	r.GET("/active-events", func(c *gin.Context) { ActiveEvents(c, queries) })
	r.GET("/previous-events", func(c *gin.Context) { PreviousEvents(c, queries) })
	r.GET("/admin", admin, AdminPanel)
	r.POST("/notifications/:id/dismiss", csrf, func(c *gin.Context) { MarkNotificationSeen(c, queries) })
	r.POST("/admin/event", admin, csrf, func(c *gin.Context) { AdminCreateEvent(c, store) })
	r.POST("/admin/event/odds", admin, csrf, func(c *gin.Context) { AdminUpdateOdds(c, store) })
	r.POST("/admin/payout", admin, csrf, func(c *gin.Context) { AdminPayoutEvent(c, store) })
	r.POST("/admin/automate/", adminAutomation, func(c *gin.Context) { AdminAutomatedEvent(c, queries, store, store) })
}
