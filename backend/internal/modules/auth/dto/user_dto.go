package dto

import "family-planner/backend/internal/model"

// ============ Request ============

type CreateUserReq struct {
	Username    string   `json:"Username" binding:"required"`
	Password    string   `json:"Password" binding:"required"`
	DisplayName string   `json:"DisplayName" binding:"required"`
	Role        string   `json:"Role" binding:"required"`
	Permissions []string `json:"Permissions"`
}

type UpdateUserReq struct {
	DisplayName *string   `json:"DisplayName"`
	Role        *string   `json:"Role"`
	Permissions *[]string `json:"Permissions"`
	Password    *string   `json:"Password"`
}

// ============ Response ============

type UserResponse struct {
	ID          uint   `json:"ID"`
	FamilyID    uint   `json:"FamilyID"`
	Username    string `json:"Username"`
	DisplayName string `json:"DisplayName"`
	Role        string `json:"Role"`
	Permissions string `json:"Permissions"`
}

func ToUserResponse(u *model.User) *UserResponse {
	if u == nil {
		return nil
	}
	return &UserResponse{
		ID:          u.ID,
		FamilyID:    u.FamilyID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		Permissions: u.Permissions,
	}
}

func ToUserResponses(users []model.User) []UserResponse {
	res := make([]UserResponse, len(users))
	for i, u := range users {
		res[i] = *ToUserResponse(&u)
	}
	return res
}
