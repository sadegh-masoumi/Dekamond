package db


import (
"fmt"
"log"
"time"


"go-otp-auth/internal/config"
"go-otp-auth/internal/domain"
"gorm.io/driver/postgres"
"gorm.io/gorm"
"gorm.io/gorm/logger"
)


func Connect(cfg config.Config) (*gorm.DB, error) {
dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC", cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort)
gormConfig := &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)}
db, err := gorm.Open(postgres.Open(dsn), gormConfig)
if err != nil { return nil, err }


// Automigrate schema
if err := db.AutoMigrate(&domain.User{}, &domain.OTP{}, &domain.OTPRequest{}); err != nil {
return nil, err
}


// Cleanup job for expired OTPs (optional best-effort)
go func() {
ticker := time.NewTicker(5 * time.Minute)
for range ticker.C {
if err := db.Where("expires_at < ?", time.Now().UTC()).Delete(&domain.OTP{}).Error; err != nil {
log.Printf("otp cleanup error: %v", err)
}
}
}()


return db, nil
}