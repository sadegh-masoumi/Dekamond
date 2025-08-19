package repo


import (
"time"
"go-otp-auth/internal/domain"
"gorm.io/gorm"
)


type UserRepo struct{ db *gorm.DB }


func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }


func (r *UserRepo) GetByPhone(phone string) (*domain.User, error) {
var u domain.User
if err := r.db.Where("phone = ?", phone).First(&u).Error; err != nil { return nil, err }
return &u, nil
}


func (r *UserRepo) GetByID(id uint) (*domain.User, error) {
var u domain.User
if err := r.db.First(&u, id).Error; err != nil { return nil, err }
return &u, nil
}


func (r *UserRepo) CreateIfNotExists(phone string) (*domain.User, error) {
var u domain.User
err := r.db.Where("phone = ?", phone).First(&u).Error
if err == nil { return &u, nil }
if err == gorm.ErrRecordNotFound {
u = domain.User{Phone: phone, RegisteredAt: time.Now().UTC()}
if err := r.db.Create(&u).Error; err != nil { return nil, err }
return &u, nil
}
return nil, err
}


func (r *UserRepo) List(search string, page, pageSize int) ([]domain.User, int64, error) {
var users []domain.User
var total int64
q := r.db.Model(&domain.User{})
if search != "" {
q = q.Where("phone ILIKE ?", "%"+search+"%")
}
if err := q.Count(&total).Error; err != nil { return nil, 0, err }
offset := (page - 1) * pageSize
if err := q.Order("id DESC").Limit(pageSize).Offset(offset).Find(&users).Error; err != nil { return nil, 0, err }
return users, total, nil
}