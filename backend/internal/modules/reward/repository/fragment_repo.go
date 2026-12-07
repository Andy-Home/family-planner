package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type FragmentRepo struct{ db *gorm.DB }

func NewFragmentRepo(db *gorm.DB) *FragmentRepo { return &FragmentRepo{db: db} }

// ============ 碎片类型 ============

func (r *FragmentRepo) CreateType(t *model.FragmentType) error {
	return r.db.Create(t).Error
}

func (r *FragmentRepo) ListTypes(familyID uint) ([]model.FragmentType, error) {
	var list []model.FragmentType
	err := r.db.Where("family_id = ?", familyID).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *FragmentRepo) FindTypeByID(familyID, id uint) (*model.FragmentType, error) {
	var t model.FragmentType
	err := r.db.Where("family_id = ?", familyID).First(&t, id).Error
	return &t, err
}

func (r *FragmentRepo) UpdateType(t *model.FragmentType) error {
	return r.db.Save(t).Error
}

func (r *FragmentRepo) DeleteType(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.FragmentType{}, id).Error
}

// ============ 碎片规则 ============

func (r *FragmentRepo) CreateRule(rule *model.FragmentRule) error {
	return r.db.Create(rule).Error
}

func (r *FragmentRepo) ListRules(familyID uint) ([]model.FragmentRule, error) {
	var list []model.FragmentRule
	err := r.db.Where("family_id = ?", familyID).Find(&list).Error
	return list, err
}

func (r *FragmentRepo) FindRuleByID(familyID, id uint) (*model.FragmentRule, error) {
	var rule model.FragmentRule
	err := r.db.Where("family_id = ?", familyID).First(&rule, id).Error
	return &rule, err
}

func (r *FragmentRepo) FindRulesByTemplate(familyID, templateID uint) ([]model.FragmentRule, error) {
	var list []model.FragmentRule
	err := r.db.Where("family_id = ? AND todo_template_id = ?", familyID, templateID).
		Find(&list).Error
	return list, err
}

func (r *FragmentRepo) UpdateRule(rule *model.FragmentRule) error {
	return r.db.Save(rule).Error
}

func (r *FragmentRepo) DeleteRule(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.FragmentRule{}, id).Error
}

// ============ 碎片流水 ============

func (r *FragmentRepo) CreateLog(log *model.FragmentLog) error {
	return r.db.Create(log).Error
}

// HasLogForSource 检查某个来源是否已产生过碎片（幂等）
func (r *FragmentRepo) HasLogForSource(sourceType string, sourceID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.FragmentLog{}).
		Where("source_type = ? AND source_id = ?", sourceType, sourceID).
		Count(&count).Error
	return count > 0, err
}

// GetBalances 获取某孩子各碎片类型的余额
func (r *FragmentRepo) GetBalances(familyID, childUserID uint) (map[uint]int, error) {
	type Result struct {
		FragmentTypeID uint
		Total          int
	}
	var results []Result
	err := r.db.Model(&model.FragmentLog{}).
		Select("fragment_type_id, COALESCE(SUM(amount), 0) as total").
		Where("family_id = ? AND child_user_id = ?", familyID, childUserID).
		Group("fragment_type_id").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[uint]int)
	for _, r := range results {
		m[r.FragmentTypeID] = r.Total
	}
	return m, nil
}

func (r *FragmentRepo) ListLogs(familyID, childUserID uint, typeID uint, limit int) ([]model.FragmentLog, error) {
	var list []model.FragmentLog
	q := r.db.Where("family_id = ? AND child_user_id = ?", familyID, childUserID).
		Order("created_at DESC")
	if typeID > 0 {
		q = q.Where("fragment_type_id = ?", typeID)
	}
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&list).Error
	return list, err
}

// DeleteLogsForSource 删除某来源的所有碎片流水
func (r *FragmentRepo) DeleteLogsForSource(sourceType string, sourceID uint) error {
	return r.db.Where("source_type = ? AND source_id = ?", sourceType, sourceID).
		Delete(&model.FragmentLog{}).Error
}
