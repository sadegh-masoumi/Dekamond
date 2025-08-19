package repo


import (
"time"
"go-otp-auth/internal/domain"
"gorm.io/gorm"
)


type OTPRepo struct{ db *gorm.DB }


func NewOTPRepo(db *gorm.DB) *OTPRepo { return &OTPRepo{db: db} }


func (r *OTPRepo) Create(phone, code string, expiresAt time.Time) error {
otp := domain.OTP{Phone: phone, Code: code, ExpiresAt: expiresAt}
return r.db.Create(&otp).Error
}


func (r *OTPRepo) Validate(phone, code string, now time.Time) (*domain.OTP, error) {
var otp domain.OTP
err := r.db.Where("phone = ? AND code = ? AND used = FALSE AND expires_at > ?", phone, code, now).Order("id DESC").First(&otp).Error
if err != nil { return nil, err }
return &otp, nil
}


func (r *OTPRepo) MarkUsed(id uint) error {
return r.db.Model(&domain.OTP{}).Where("id = ?", id).Update("used", true).Error
}