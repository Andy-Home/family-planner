package contract

import "family-planner/backend/internal/model"

type FragmentRepository interface {
	CreateType(t *model.FragmentType) error
	ListTypes(familyID uint) ([]model.FragmentType, error)
	FindTypeByID(familyID, id uint) (*model.FragmentType, error)
	UpdateType(t *model.FragmentType) error
	DeleteType(familyID, id uint) error

	CreateRule(rule *model.FragmentRule) error
	ListRules(familyID uint) ([]model.FragmentRule, error)
	FindRuleByID(familyID, id uint) (*model.FragmentRule, error)
	FindRulesByTemplate(familyID, templateID uint) ([]model.FragmentRule, error)
	UpdateRule(rule *model.FragmentRule) error
	DeleteRule(familyID, id uint) error

	CreateLog(log *model.FragmentLog) error
	HasLogForSource(sourceType string, sourceID uint) (bool, error)
	GetBalances(familyID, childUserID uint) (map[uint]int, error)
	ListLogs(familyID, childUserID uint, typeID uint, limit int) ([]model.FragmentLog, error)
	DeleteLogsForSource(sourceType string, sourceID uint) error
}
