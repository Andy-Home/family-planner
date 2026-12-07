package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/todo/dto"
	"family-planner/backend/internal/util"
)

const (
	maxAttachmentSize     = 10 * 1024 * 1024
	maxAttachmentsPerTodo = 5
)

var allowedMimeTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/pdf": true,
}

func (s *TodoService) UploadAttachment(familyID, currentUserID, todoID uint, fileHeader *multipart.FileHeader, uploadDir string) (*dto.AttachmentResult, error) {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权操作该待办")
	}
	count, err := s.repo.CountAttachments(todoID)
	if err != nil {
		return nil, err
	}
	if count >= maxAttachmentsPerTodo {
		return nil, fmt.Errorf("每个待办最多 %d 个附件", maxAttachmentsPerTodo)
	}
	if fileHeader.Size > maxAttachmentSize {
		return nil, errors.New("文件大小不能超过 10MB")
	}
	contentType := fileHeader.Header.Get("Content-Type")
	if !allowedMimeTypes[contentType] {
		return nil, errors.New("不支持的文件类型")
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()

	now := util.Now()
	relativeDir := filepath.Join(
		fmt.Sprintf("family_%d", familyID),
		fmt.Sprintf("todo_%d_%02d", now.Year(), now.Month()),
	)
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	uniqueName := fmt.Sprintf("%d_%d%s", now.UnixNano(), currentUserID, ext)
	relativePath := filepath.Join(relativeDir, uniqueName)
	absPath := filepath.Join(uploadDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return nil, err
	}
	dst, err := os.Create(absPath)
	if err != nil {
		return nil, err
	}
	defer func() { _ = dst.Close() }()
	if _, err := io.Copy(dst, src); err != nil {
		_ = os.Remove(absPath)
		return nil, err
	}

	att := &model.TodoAttachment{
		TodoID:     todoID,
		FamilyID:   familyID,
		FileName:   fileHeader.Filename,
		FilePath:   relativePath,
		FileSize:   fileHeader.Size,
		MimeType:   contentType,
		UploadedBy: currentUserID,
		SortOrder:  int(count),
	}
	if err := s.repo.CreateAttachment(att); err != nil {
		_ = os.Remove(absPath)
		return nil, err
	}
	return &dto.AttachmentResult{
		ID:       att.ID,
		FileName: att.FileName,
		FileSize: att.FileSize,
		MimeType: att.MimeType,
	}, nil
}

func (s *TodoService) ListAttachments(familyID, currentUserID, todoID uint) ([]model.TodoAttachment, error) {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权访问该待办")
	}
	return s.repo.ListAttachments(todoID)
}

func (s *TodoService) GetAttachment(familyID, id uint) (*model.TodoAttachment, error) {
	return s.repo.FindAttachmentByID(familyID, id)
}

func (s *TodoService) DeleteAttachment(familyID, currentUserID, id uint, uploadDir string) error {
	att, err := s.repo.FindAttachmentByID(familyID, id)
	if err != nil {
		return errors.New("附件不存在")
	}
	absPath := filepath.Join(uploadDir, att.FilePath)
	_ = os.Remove(absPath)
	return s.repo.DeleteAttachment(familyID, id)
}

// ReorderAttachments 更新附件排序
func (s *TodoService) ReorderAttachments(familyID, currentUserID, todoID uint, attachmentIDs []uint) error {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权操作")
	}
	return s.repo.UpdateAttachmentSortOrders(todoID, attachmentIDs)
}
