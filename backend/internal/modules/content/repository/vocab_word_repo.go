package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type VocabWordRepo struct{ db *gorm.DB }

func NewVocabWordRepo(db *gorm.DB) *VocabWordRepo {
	return &VocabWordRepo{db: db}
}

// UpsertWords 批量插入或更新单词（基于 spelling 唯一索引）
func (r *VocabWordRepo) UpsertWords(words []model.Word) error {
	if len(words) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "spelling"}},
		DoUpdates: clause.AssignmentColumns([]string{"maimemo_vocabulary_id", "updated_at"}),
	}).Create(&words).Error
}

// FindWordIDsBySpellings 根据拼写批量获取 Word ID
func (r *VocabWordRepo) FindWordIDsBySpellings(spellings []string) (map[string]uint, error) {
	var words []model.Word
	err := r.db.Select("id", "spelling").Where("spelling IN ?", spellings).Find(&words).Error
	if err != nil {
		return nil, err
	}
	result := make(map[string]uint)
	for _, w := range words {
		result[w.Spelling] = w.ID
	}
	return result, nil
}

// UpsertUserWords 批量插入或更新用户关联（基于 user_id + word_id 唯一索引）
func (r *VocabWordRepo) UpsertUserWords(userWords []model.UserWord) error {
	if len(userWords) == 0 {
		return nil
	}
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "word_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "last_synced_at", "updated_at"}),
	}).Create(&userWords).Error
}

// CountLearned 统计总已学词汇量
func (r *VocabWordRepo) CountLearned(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserWord{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

// CountRecent 统计最近 N 天学习的词汇量
func (r *VocabWordRepo) CountRecent(userID uint, days int) (int64, error) {
	var count int64
	err := r.db.Model(&model.UserWord{}).
		Where("user_id = ? AND last_synced_at >= DATE_SUB(NOW(), INTERVAL ? DAY)", userID, days).
		Count(&count).Error
	return count, err
}

// FindTodayNewWords 查询今日同步的新词
func (r *VocabWordRepo) FindTodayNewWords(userID uint) ([]model.Word, error) {
	var words []model.Word
	// 连表查询：user_words 中 last_synced_at 是今天的词
	err := r.db.Table("words").
		Joins("JOIN user_words ON user_words.word_id = words.id").
		Where("user_words.user_id = ? AND DATE(user_words.last_synced_at) = CURRENT_DATE", userID).
		Find(&words).Error
	return words, err
}

// FindRecentBackgroundWords 随机抽取最近 7 天的背景词（排除今日新词）
func (r *VocabWordRepo) FindRecentBackgroundWords(userID uint, limit int) ([]model.Word, error) {
	var words []model.Word
	err := r.db.Table("words").
		Joins("JOIN user_words ON user_words.word_id = words.id").
		Where("user_words.user_id = ? AND user_words.last_synced_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)", userID).
		Where("DATE(user_words.last_synced_at) < CURRENT_DATE"). // 排除今日
		Order("RAND()").                                         // MySQL 随机排序
		Limit(limit).
		Find(&words).Error
	return words, err
}
