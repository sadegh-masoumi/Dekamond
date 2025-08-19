package util


import "go-otp-auth/internal/domain"


func NormalizePagination(q domain.ListUsersQuery) domain.ListUsersQuery {
if q.Page <= 0 { q.Page = 1 }
if q.PageSize <= 0 || q.PageSize > 200 { q.PageSize = 20 }
return q
}


func Contains(s, sub string) bool {
return len(s) >= len(sub) && (stringIndex(s, sub) >= 0)
}


func stringIndex(s, sub string) int {
for i := 0; i+len(sub) <= len(s); i++ {
if s[i:i+len(sub)] == sub { return i }
}
return -1
}