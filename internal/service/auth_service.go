package service



import (
"crypto/rand"
"fmt"
"log"
"math/big"
"time"

"go-otp-auth/internal/config"
"go-otp-auth/internal/repo"
"go-otp-auth/internal/domain"


"github.com/golang-jwt/jwt/v5"
)


type AuthService struct {
cfg config.Config
users *repo.UserRepo
otps *repo.OTPRepo
rate *repo.RateRepo
}


func NewAuthService(cfg config.Config, users *repo.UserRepo, otps *repo.OTPRepo, rate *repo.RateRepo) *AuthService {
return &AuthService{cfg: cfg, users: users, otps: otps, rate: rate}
}


const (
otpTTL = 2 * time.Minute
otpWindowLimit = 3
rateWindow = 10 * time.Minute
)


func (s *AuthService) RequestOTP(input domain.RequestOTPInput) error {
// Rate limiting
since := time.Now().UTC().Add(-rateWindow)
cnt, err := s.rate.CountSince(input.Phone, since)
if err != nil { return err }
if cnt >= otpWindowLimit {
return fmt.Errorf("rate limit exceeded: max %d per %s", otpWindowLimit, rateWindow)
}


code := generateNumericCode(6)
expires := time.Now().UTC().Add(otpTTL)
if err := s.otps.Create(input.Phone, code, expires); err != nil { return err }
if err := s.rate.Record(input.Phone); err != nil { return err }


// Print to console as required
log.Printf("OTP for %s is %s (expires in %v)", input.Phone, code, otpTTL)
return nil
}


func (s *AuthService) VerifyOTP(input domain.VerifyOTPInput) (string, *domain.User, error) {
now := time.Now().UTC()
otp, err := s.otps.Validate(input.Phone, input.Code, now)
if err != nil { return "", nil, fmt.Errorf("invalid or expired otp") }


// mark used
_ = s.otps.MarkUsed(otp.ID)


// upsert user
user, err := s.users.CreateIfNotExists(input.Phone)
if err != nil { return "", nil, err }


token, err := s.issueJWT(user)
if err != nil { return "", nil, err }
return token, user, nil
}


func (s *AuthService) issueJWT(u *domain.User) (string, error) {
exp := time.Now().Add(time.Duration(s.cfg.TokenTTLHours) * time.Hour)
claims := jwt.MapClaims{
"sub": fmt.Sprintf("%d", u.ID),
"phone": u.Phone,
"exp": exp.Unix(),
}
t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
return t.SignedString([]byte(s.cfg.JWTSecret))
}


func generateNumericCode(n int) string {
max := big.NewInt(10)
out := make([]byte, n)
for i := 0; i < n; i++ {
r, _ := rand.Int(rand.Reader, max)
out[i] = byte('0') + byte(r.Int64())
}
return string(out)
}