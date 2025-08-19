package http


import (
"net/http"


"go-otp-auth/internal/config"
"go-otp-auth/internal/repo"
"go-otp-auth/internal/service"


"github.com/gin-gonic/gin"
"gorm.io/gorm"
)


func NewRouter(cfg config.Config, db *gorm.DB) *gin.Engine {
r := gin.Default()


// health
r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })


// swagger (serve static openapi)
r.StaticFile("/openapi.yaml", "internal/transport/docs/openapi.yaml")


// wiring
userRepo := repo.NewUserRepo(db)
otpRepo := repo.NewOTPRepo(db)
rateRepo := repo.NewRateRepo(db)
authSvc := service.NewAuthService(cfg, userRepo, otpRepo, rateRepo)
userSvc := service.NewUserService(userRepo)
h := &Handlers{Auth: authSvc, Users: userSvc}


// routes
auth := r.Group("/auth")
{
auth.POST("/request-otp", h.RequestOTP)
auth.POST("/verify-otp", h.VerifyOTP)
}


jwt := NewJWTAuth(cfg.JWTSecret)
users := r.Group("/users", jwt.Middleware())
{
users.GET("/:id", h.GetUser)
users.GET("", h.ListUsers)
}


return r
}