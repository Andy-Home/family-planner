package dto

type UpdatePendingReq struct {
	CourseID uint    `json:"CourseID"`
	Amount   float64 `json:"Amount"`
	Note     string  `json:"Note"`
}
