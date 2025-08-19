package http


import (
"net/http"
"strings"


"github.com/gin-gonic/gin"
"github.com/golang-jwt/jwt/v5"
)


type JWTAuth struct{ secret []byte }


func NewJWTAuth(secret string) *JWTAuth { return &JWTAuth{secret: []byte(secret)} }


func (m *JWTAuth) Middleware() gin.HandlerFunc {
return func(c *gin.Context) {
auth := c.GetHeader("Authorization")
parts := strings.SplitN(auth, " ", 2)
if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
return
}
tkn, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) { return m.secret, nil })
if err != nil || !tkn.Valid {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
return
}
claims, ok := tkn.Claims.(jwt.MapClaims)
if !ok {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
return
}
c.Set("claims", claims)
c.Next()
}
}