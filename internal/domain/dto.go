package domain


type RequestOTPInput struct {
Phone string `json:"phone" binding:"required"`
}


type VerifyOTPInput struct {
Phone string `json:"phone" binding:"required"`
Code string `json:"code" binding:"required"`
}


// Pagination


type ListUsersQuery struct {
Search string `form:"search"`
Page int `form:"page,default=1"`
PageSize int `form:"page_size,default=20"`
}