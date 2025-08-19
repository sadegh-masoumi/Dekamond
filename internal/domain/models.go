package domain


import "time"


type User struct {
ID uint `gorm:"primaryKey" json:"id"`
Phone string `gorm:"uniqueIndex;size:32;not null" json:"phone"`
RegisteredAt time.Time `gorm:"not null" json:"registered_at"`
}


type OTP struct {
ID uint `gorm:"primaryKey"`
Phone string `gorm:"index;size:32;not null"`
Code string `gorm:"size:8;not null"`
ExpiresAt time.Time `gorm:"index;not null"`
Used bool `gorm:"not null;default:false"`
CreatedAt time.Time
}


// For rate-limiting: track OTP request events
type OTPRequest struct {
ID uint `gorm:"primaryKey"`
Phone string `gorm:"index;size:32;not null"`
CreatedAt time.Time `gorm:"index;not null"`
}