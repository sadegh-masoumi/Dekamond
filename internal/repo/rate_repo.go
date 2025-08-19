package repo


import (
"time"
"go-otp-auth/internal/domain"
"gorm.io/gorm"
)


type RateRepo struct{ db *gorm.DB }


func NewRateRepo(db *gorm.DB) *RateRepo { return &RateRepo{db: db} }


func (r *RateRepo) Record(phone string) error {
return r.db.Create(&domain.OTPRequest{Phone: phone, CreatedAt: time.Now().UTC()}).Error
}


func (r *RateRepo) CountSince(phone string, since time.Time) (int64, error) {
var cnt int64
if err := r.db.Model(&domain.OTPRequest{}).Where("phone = ? AND created_at > ?", phone, since).Count(&cnt).Error; err != nil { return 0, err }
return cnt, nil
}