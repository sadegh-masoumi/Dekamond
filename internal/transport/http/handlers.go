package http


import (
"net/http"
"strconv"


"go-otp-auth/internal/domain"
"go-otp-auth/internal/service"
"go-otp-auth/pkg/util"


"github.com/gin-gonic/gin"
"gorm.io/gorm"
)


type Handlers struct {
Auth *service.AuthService
Users *service.UserService
}


func (h *Handlers) RequestOTP(c *gin.Context) {
var in domain.RequestOTPInput
if err := c.ShouldBindJSON(&in); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}
if err := h.Auth.RequestOTP(in); err != nil {
status := http.StatusInternalServerError
if gorm.ErrRecordNotFound != nil { /* noop */ }
if err.Error() != "" && util.Contains(err.Error(), "rate limit exceeded") {
status = http.StatusTooManyRequests
}
c.JSON(status, gin.H{"error": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"message": "OTP generated (check server logs)"})
}


func (h *Handlers) VerifyOTP(c *gin.Context) {
var in domain.VerifyOTPInput
if err := c.ShouldBindJSON(&in); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}
token, user, err := h.Auth.VerifyOTP(in)
if err != nil {
c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
return
}
c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
}


func (h *Handlers) GetUser(c *gin.Context) {
id, err := strconv.Atoi(c.Param("id"))
if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"}); return }
u, err := h.Users.Get(uint(id))
if err != nil { c.JSON(http.StatusNotFound, gin.H{"error": "not found"}); return }
c.JSON(http.StatusOK, u)
}


func (h *Handlers) ListUsers(c *gin.Context) {
var q domain.ListUsersQuery
if err := c.ShouldBindQuery(&q); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
q = util.NormalizePagination(q)
items, total, err := h.Users.List(q)
if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
c.JSON(http.StatusOK, gin.H{
"items": items,
"total": total,
"page": q.Page,
"page_size": q.PageSize,
})
}