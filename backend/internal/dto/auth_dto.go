package dto

// RegisterReq 注册请求
type RegisterReq struct {
	FamilyName  string `json:"FamilyName" binding:"required"`
	Username    string `json:"Username" binding:"required"`
	Password    string `json:"Password" binding:"required"`
	DisplayName string `json:"DisplayName" binding:"required"`
}

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"Username" binding:"required"`
	Password string `json:"Password" binding:"required"`
}
