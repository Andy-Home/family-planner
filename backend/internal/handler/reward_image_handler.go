package handler

import (
	"family-planner/backend/internal/util"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type RewardImageHandler struct {
	uploadDir string
}

func NewRewardImageHandler(uploadDir string) *RewardImageHandler {
	return &RewardImageHandler{uploadDir: uploadDir}
}

var allowedRewardImageTypes = map[string]bool{
	"image/jpeg":    true,
	"image/png":     true,
	"image/gif":     true,
	"image/webp":    true,
	"image/svg+xml": true,
}

type UploadImageResp struct {
	URL string `json:"URL"`
}

// Upload 上传奖励图片
func (h *RewardImageHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	if fileHeader.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "图片大小不能超过 5MB"})
		return
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if !allowedRewardImageTypes[contentType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 jpg/png/gif/webp/svg"})
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer src.Close()

	now := util.Now()
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	uniqueName := fmt.Sprintf("%d%s", now.UnixNano(), ext)
	relativePath := filepath.Join("rewards", uniqueName)
	absPath := filepath.Join(h.uploadDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	dst, err := os.Create(absPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(absPath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": UploadImageResp{
			URL: "/api/v1/public/uploads/" + filepath.ToSlash(relativePath),
		},
	})
}

// Serve 公开静态文件服务
func (h *RewardImageHandler) Serve(c *gin.Context) {
	path := c.Param("path")
	if path == "" || strings.Contains(path, "..") {
		c.Status(http.StatusBadRequest)
		return
	}
	absPath := filepath.Join(h.uploadDir, path)
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		c.Status(http.StatusNotFound)
		return
	}
	c.File(absPath)
}
