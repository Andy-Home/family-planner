package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"family-planner/backend/internal/client/maimemo"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/content/dto"
	"family-planner/backend/internal/modules/content/repository"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"
)

type VocabService struct {
	settingRepo   contract.UserVocabSettingRepository
	wordRepo      *repository.VocabWordRepo
	maimemoClient *maimemo.Client
	encryptionKey []byte
}

func NewVocabService(
	wordRepo *repository.VocabWordRepo,
	settingRepo contract.UserVocabSettingRepository,
	maimemoClient *maimemo.Client,
	encryptionKey string,
) *VocabService {
	return &VocabService{
		wordRepo:      wordRepo,
		settingRepo:   settingRepo,
		maimemoClient: maimemoClient,
		encryptionKey: []byte(encryptionKey),
	}
}

// maskToken 将 Token 掩码显示，如 "abcd****wxyz"
func maskToken(token string) string {
	if len(token) <= 8 {
		return "****"
	}
	return token[:4] + "****" + token[len(token)-4:]
}

// SaveToken 保存并验证 Token
func (s *VocabService) SaveToken(ctx context.Context, userID uint, req dto.SaveMaimemoTokenReq) (*dto.SaveMaimemoTokenResp, error) {
	if len(req.Token) < 10 {
		return nil, errors.New("token 长度不合法")
	}

	// 1. 连通性校验：先用传进来的 Token 试一下，通过了才存库
	_, err := s.maimemoClient.QueryStudyRecordsCount(ctx, req.Token)
	if err != nil {
		if errors.Is(err, maimemo.ErrTokenInvalid) {
			return nil, errors.New("token 无效或已过期")
		}
		return nil, fmt.Errorf("验证 Token 失败: %w", err)
	}

	// 2. AES-GCM 加密
	encrypted, err := util.EncryptToken(req.Token, s.encryptionKey)
	if err != nil {
		return nil, errors.New("token 加密失败")
	}

	// 3. 查旧记录或初始化新记录
	setting, err := s.settingRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}
	if setting == nil {
		setting = &model.UserVocabSetting{UserID: userID}
	}

	now := time.Now()
	setting.MaimemoTokenEncrypted = encrypted
	setting.MaimemoTokenUpdatedAt = &now
	setting.TokenInvalidAt = nil // 既然验证通过了，清除失效标记

	// 4. 保存到数据库
	if err := s.settingRepo.Save(setting); err != nil {
		return nil, err
	}

	return &dto.SaveMaimemoTokenResp{
		Configured:  true,
		MaskedToken: maskToken(req.Token),
		UpdatedAt:   now.Format(time.RFC3339),
	}, nil
}

// GetTokenStatus 查询 Token 状态
func (s *VocabService) GetTokenStatus(userID uint) (*dto.MaimemoTokenStatusResp, error) {
	setting, err := s.settingRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if setting == nil || setting.MaimemoTokenEncrypted == "" {
		return &dto.MaimemoTokenStatusResp{Configured: false}, nil
	}

	// 解密并掩码
	plainToken, err := util.DecryptToken(setting.MaimemoTokenEncrypted, s.encryptionKey)
	if err != nil {
		return nil, errors.New("token 读取失败，请重新配置")
	}

	resp := &dto.MaimemoTokenStatusResp{
		Configured:   true,
		MaskedToken:  maskToken(plainToken),
		TokenInvalid: setting.TokenInvalidAt != nil,
	}

	if setting.MaimemoTokenUpdatedAt != nil {
		resp.UpdatedAt = setting.MaimemoTokenUpdatedAt.Format(time.RFC3339)
	}

	// 如果有最后验证时间，可以加到结构体里（这里用 UpdatedAt 代替）
	resp.LastVerifiedAt = resp.UpdatedAt

	return resp, nil
}

// VerifyToken 测试连通性
func (s *VocabService) VerifyToken(ctx context.Context, userID uint) error {
	setting, err := s.settingRepo.FindByUserID(userID)
	if err != nil || setting == nil {
		return errors.New("未配置 Token")
	}

	plainToken, err := util.DecryptToken(setting.MaimemoTokenEncrypted, s.encryptionKey)
	if err != nil {
		return errors.New("token 解密失败")
	}

	_, err = s.maimemoClient.QueryStudyRecordsCount(ctx, plainToken)
	if err != nil {
		if errors.Is(err, maimemo.ErrTokenInvalid) {
			// 把失效状态标记到数据库
			now := time.Now()
			setting.TokenInvalidAt = &now
			_ = s.settingRepo.Save(setting)
			return errors.New("token 已失效，请重新配置")
		}
		return err
	}

	// 验证成功，清除失效标记
	if setting.TokenInvalidAt != nil {
		setting.TokenInvalidAt = nil
		_ = s.settingRepo.Save(setting)
	}

	return nil
}

// getPlainToken 辅助方法：获取并解密 Token
func (s *VocabService) getPlainToken(userID uint) (string, error) {
	setting, err := s.settingRepo.FindByUserID(userID)
	if err != nil || setting == nil || setting.MaimemoTokenEncrypted == "" {
		return "", errors.New("未配置 Token")
	}
	return util.DecryptToken(setting.MaimemoTokenEncrypted, s.encryptionKey)
}

// SyncFull 全量同步
func (s *VocabService) SyncFull(ctx context.Context, userID uint) (*dto.SyncResultResp, error) {
	token, err := s.getPlainToken(userID)
	if err != nil {
		return nil, err
	}

	// 1. 查询同步前的数据库总条数
	beforeCount, err := s.wordRepo.CountLearned(userID)
	if err != nil {
		return nil, fmt.Errorf("获取同步前数据量失败: %w", err)
	}

	// 2. 获取墨墨端总数
	total, err := s.maimemoClient.QueryStudyRecordsCount(ctx, token)
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return &dto.SyncResultResp{Total: beforeCount, Added: 0}, nil
	}

	// 3. 循环拉取并入库
	limit := 1000
	lastIndex := ""
	syncedCount := 0

	for syncedCount < int(total) {
		records, nextCursor, err := s.maimemoClient.QueryStudyRecords(ctx, token, limit, lastIndex)
		if err != nil {
			return nil, fmt.Errorf("拉取记录失败 (cursor %s): %w", lastIndex, err)
		}
		if len(records) == 0 {
			break
		}

		if err := s.saveRecordsToDB(userID, records); err != nil {
			return nil, fmt.Errorf("入库失败: %w", err)
		}

		syncedCount += len(records)
		if nextCursor == "" || nextCursor == lastIndex {
			break
		}
		lastIndex = nextCursor
	}

	// 4. 查询同步后的数据库总条数
	afterCount, err := s.wordRepo.CountLearned(userID)
	if err != nil {
		return nil, fmt.Errorf("获取同步后数据量失败: %w", err)
	}

	// 5. 计算差值
	added := afterCount - beforeCount
	if added < 0 {
		added = 0 // 防御性处理
	}

	return &dto.SyncResultResp{
		Total: afterCount,
		Added: added,
	}, nil
}

// SyncToday 今日同步
func (s *VocabService) SyncToday(ctx context.Context, userID uint) (int, error) {
	token, err := s.getPlainToken(userID)
	if err != nil {
		return 0, err
	}

	records, err := s.maimemoClient.GetTodayItems(ctx, token, 200)
	if err != nil {
		return 0, err
	}

	if err := s.saveRecordsToDB(userID, records); err != nil {
		return 0, err
	}
	return len(records), nil
}

// saveRecordsToDB 将墨墨返回的 records 保存到数据库
func (s *VocabService) saveRecordsToDB(userID uint, records []maimemo.StudyRecord) error {
	if len(records) == 0 {
		return nil
	}

	now := time.Now()
	spellings := make([]string, 0, len(records))
	wordsToInsert := make([]model.Word, 0, len(records))

	for _, r := range records {
		spellings = append(spellings, r.Spelling)
		wordsToInsert = append(wordsToInsert, model.Word{
			Spelling:            r.Spelling,
			MaimemoVocabularyID: r.VocabularyID,
		})
	}

	// 1. 批量 Upsert Words
	if err := s.wordRepo.UpsertWords(wordsToInsert); err != nil {
		return err
	}

	// 2. 查出所有 Word ID
	wordIDMap, err := s.wordRepo.FindWordIDsBySpellings(spellings)
	if err != nil {
		return err
	}

	// 3. 组装 UserWords
	userWords := make([]model.UserWord, 0, len(records))
	for _, r := range records {
		wid, ok := wordIDMap[r.Spelling]
		if !ok {
			continue
		} // 理论上不会发生

		userWords = append(userWords, model.UserWord{
			UserID:       userID,
			WordID:       wid,
			Status:       r.Status,
			LastSyncedAt: now,
		})
	}

	// 4. 批量 Upsert UserWords
	return s.wordRepo.UpsertUserWords(userWords)
}

// GetStats 获取词汇统计
func (s *VocabService) GetStats(userID uint) (*dto.WordStatsResp, error) {
	total, _ := s.wordRepo.CountLearned(userID)
	recent7d, _ := s.wordRepo.CountRecent(userID, 7)

	// 找最后一次同步时间
	setting, _ := s.settingRepo.FindByUserID(userID)
	lastSync := ""
	if setting != nil && setting.MaimemoTokenUpdatedAt != nil {
		lastSync = setting.MaimemoTokenUpdatedAt.Format(time.RFC3339)
	}

	return &dto.WordStatsResp{
		TotalLearned:  total,
		Recent7dCount: recent7d,
		TodayNewCount: 0, // 这个可以在后续调 get_today_items 入库时，通过额外查询计算
		LastSyncedAt:  lastSync,
	}, nil
}
