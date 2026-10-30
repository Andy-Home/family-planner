package testutil

import (
	"errors"

	"family-planner/backend/internal/model"
)

// ============ FakePointRepo ============

type FakePointRepo struct {
	Logs []model.RewardPointLog
}

func (f *FakePointRepo) CreateLog(log *model.RewardPointLog) error {
	f.Logs = append(f.Logs, *log)
	return nil
}

func (f *FakePointRepo) HasLogForTodo(todoID uint) (bool, error) {
	for _, l := range f.Logs {
		if l.TodoID == todoID {
			return true, nil
		}
	}
	return false, nil
}

func (f *FakePointRepo) DeleteLogsForTodo(todoID uint) error {
	kept := make([]model.RewardPointLog, 0, len(f.Logs))
	for _, l := range f.Logs {
		if l.TodoID != todoID {
			kept = append(kept, l)
		}
	}
	f.Logs = kept
	return nil
}
func (f *FakePointRepo) GetBalance(familyID, childUserID uint) (int, error) { return 0, nil }

func (f *FakePointRepo) ListLogs(familyID, childUserID uint, limit int) ([]model.RewardPointLog, error) {
	return f.Logs, nil
}

// ============ FakeFragmentRepo ============

type FakeFragmentRepo struct {
	Rules []model.FragmentRule
	Logs  []model.FragmentLog
}

func (f *FakeFragmentRepo) FindRulesByTemplate(familyID, templateID uint) ([]model.FragmentRule, error) {
	res := make([]model.FragmentRule, 0)
	for _, r := range f.Rules {
		if r.TodoTemplateID == templateID {
			res = append(res, r)
		}
	}
	return res, nil
}

func (f *FakeFragmentRepo) HasLogForSource(sourceType string, sourceID uint) (bool, error) {
	for _, l := range f.Logs {
		if l.SourceType == sourceType && l.SourceID == sourceID {
			return true, nil
		}
	}
	return false, nil
}

func (f *FakeFragmentRepo) CreateLog(log *model.FragmentLog) error {
	f.Logs = append(f.Logs, *log)
	return nil
}

func (f *FakeFragmentRepo) DeleteLogsForSource(sourceType string, sourceID uint) error {
	kept := make([]model.FragmentLog, 0, len(f.Logs))
	for _, l := range f.Logs {
		if l.SourceType != sourceType || l.SourceID != sourceID {
			kept = append(kept, l)
		}
	}
	f.Logs = kept
	return nil
}

func (f *FakeFragmentRepo) CreateType(t *model.FragmentType) error { return nil }

func (f *FakeFragmentRepo) ListTypes(familyID uint) ([]model.FragmentType, error) { return nil, nil }

func (f *FakeFragmentRepo) FindTypeByID(familyID, id uint) (*model.FragmentType, error) {
	return &model.FragmentType{}, nil
}

func (f *FakeFragmentRepo) UpdateType(t *model.FragmentType) error { return nil }

func (f *FakeFragmentRepo) DeleteType(familyID, id uint) error { return nil }

func (f *FakeFragmentRepo) CreateRule(rule *model.FragmentRule) error { return nil }

func (f *FakeFragmentRepo) ListRules(familyID uint) ([]model.FragmentRule, error) { return nil, nil }

func (f *FakeFragmentRepo) FindRuleByID(familyID, id uint) (*model.FragmentRule, error) {
	return nil, nil
}

func (f *FakeFragmentRepo) UpdateRule(rule *model.FragmentRule) error { return nil }

func (f *FakeFragmentRepo) DeleteRule(familyID, id uint) error { return nil }

// GetBalances 从 Logs 汇总每个碎片类型的余额（真实计算，不是空实现）
func (f *FakeFragmentRepo) GetBalances(familyID, childUserID uint) (map[uint]int, error) {
	result := make(map[uint]int)
	for _, l := range f.Logs {
		if l.FamilyID == familyID && l.ChildUserID == childUserID {
			result[l.FragmentTypeID] += l.Amount
		}
	}
	return result, nil
}

func (f *FakeFragmentRepo) ListLogs(familyID, childUserID uint, typeID uint, limit int) ([]model.FragmentLog, error) {
	return nil, nil
}

// ============ FakePendingConsumptionRepo ============

type FakePendingConsumptionRepo struct {
	Records map[uint]*model.PendingConsumption
	NextID  uint
}

func NewFakePendingConsumptionRepo() *FakePendingConsumptionRepo {
	return &FakePendingConsumptionRepo{
		Records: make(map[uint]*model.PendingConsumption),
		NextID:  1,
	}
}

// ensureInit 支持 `&FakePendingConsumptionRepo{}` 这种无字段初始化
func (f *FakePendingConsumptionRepo) ensureInit() {
	if f.Records == nil {
		f.Records = make(map[uint]*model.PendingConsumption)
		f.NextID = 1
	}
}

func (f *FakePendingConsumptionRepo) Create(p *model.PendingConsumption) error {
	f.ensureInit()
	p.ID = f.NextID
	f.NextID++
	f.Records[p.ID] = p
	return nil
}

func (f *FakePendingConsumptionRepo) FindByID(familyID, id uint) (*model.PendingConsumption, error) {
	f.ensureInit()
	p, ok := f.Records[id]
	if !ok || p.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return p, nil
}

func (f *FakePendingConsumptionRepo) Update(p *model.PendingConsumption) error {
	f.ensureInit()
	f.Records[p.ID] = p
	return nil
}

// 其余方法保持空实现
func (f *FakePendingConsumptionRepo) FindByTodoID(todoID uint) (*model.PendingConsumption, error) {
	return nil, nil
}
func (f *FakePendingConsumptionRepo) ListPending(familyID uint) ([]model.PendingConsumption, error) {
	return nil, nil
}
func (f *FakePendingConsumptionRepo) ListByStatus(familyID uint, status string) ([]model.PendingConsumption, error) {
	return nil, nil
}
func (f *FakePendingConsumptionRepo) DeleteByTodoID(todoID uint) error { return nil }
func (f *FakePendingConsumptionRepo) CountPending(familyID uint) (int64, error) {
	return 0, nil
}
