package service

import (
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type FragmentService struct {
	repo *repository.FragmentRepo
}

func NewFragmentService(repo *repository.FragmentRepo) *FragmentService {
	return &FragmentService{repo: repo}
}

// ============ 碎片类型 ============

type FragmentTypeReq struct {
	Name    string
	Icon    string
	IconURL string `json:"IconURL"`
	Color   string
}

func (s *FragmentService) CreateType(familyID uint, req FragmentTypeReq) (*model.FragmentType, error) {
	t := &model.FragmentType{
		FamilyID: familyID,
		Name:     req.Name,
		Icon:     req.Icon,
		IconURL:  req.IconURL,
		Color:    req.Color,
	}
	if err := s.repo.CreateType(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *FragmentService) ListTypes(familyID uint) ([]model.FragmentType, error) {
	return s.repo.ListTypes(familyID)
}

func (s *FragmentService) UpdateType(familyID, id uint, req FragmentTypeReq) error {
	t, err := s.repo.FindTypeByID(familyID, id)
	if err != nil {
		return errors.New("碎片类型不存在")
	}
	t.Name = req.Name
	t.Icon = req.Icon
	t.IconURL = req.IconURL
	t.Color = req.Color
	return s.repo.UpdateType(t)
}

func (s *FragmentService) DeleteType(familyID, id uint) error {
	return s.repo.DeleteType(familyID, id)
}

// ============ 碎片规则 ============

type FragmentRuleReq struct {
	TodoTemplateID      uint
	FragmentTypeID      uint
	AmountPerCompletion int
}

func (s *FragmentService) CreateRule(familyID uint, req FragmentRuleReq) (*model.FragmentRule, error) {
	if req.AmountPerCompletion <= 0 {
		req.AmountPerCompletion = 1
	}
	rule := &model.FragmentRule{
		FamilyID:            familyID,
		TodoTemplateID:      req.TodoTemplateID,
		FragmentTypeID:      req.FragmentTypeID,
		AmountPerCompletion: req.AmountPerCompletion,
	}
	if err := s.repo.CreateRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *FragmentService) ListRules(familyID uint) ([]model.FragmentRule, error) {
	return s.repo.ListRules(familyID)
}

func (s *FragmentService) UpdateRule(familyID, id uint, req FragmentRuleReq) error {
	rule, err := s.repo.FindRuleByID(familyID, id)
	if err != nil {
		return errors.New("碎片规则不存在")
	}
	if req.AmountPerCompletion <= 0 {
		req.AmountPerCompletion = 1
	}
	rule.TodoTemplateID = req.TodoTemplateID
	rule.FragmentTypeID = req.FragmentTypeID
	rule.AmountPerCompletion = req.AmountPerCompletion
	return s.repo.UpdateRule(rule)
}

func (s *FragmentService) DeleteRule(familyID, id uint) error {
	return s.repo.DeleteRule(familyID, id)
}

// ============ 完成时掉落碎片 ============

// AwardFragmentsForCompletion 完成待办时发放碎片（幂等）
func (s *FragmentService) AwardFragmentsForCompletion(familyID uint, todo *model.Todo) error {
	if todo.TemplateID == 0 {
		return nil
	}
	// 检查是否已发过
	has, err := s.repo.HasLogForSource("complete", todo.ID)
	if err != nil {
		return err
	}
	if has {
		return nil
	}

	// 查模板的所有碎片规则
	rules, err := s.repo.FindRulesByTemplate(familyID, todo.TemplateID)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		log := &model.FragmentLog{
			FamilyID:       familyID,
			ChildUserID:    todo.AssigneeID,
			FragmentTypeID: rule.FragmentTypeID,
			Amount:         rule.AmountPerCompletion,
			SourceType:     "complete",
			SourceID:       todo.ID,
			Note:           todo.Title,
		}
		if err := s.repo.CreateLog(log); err != nil {
			return err
		}
	}
	return nil
}

// RevokeFragments 撤销某待办的碎片
func (s *FragmentService) RevokeFragments(familyID uint, todo *model.Todo) error {
	return s.repo.DeleteLogsForSource("complete", todo.ID)
}

// ============ 余额与流水 ============

type FragmentBalance struct {
	TypeID  uint   `json:"TypeID"`
	Name    string `json:"Name"`
	Icon    string `json:"Icon"`
	IconURL string `json:"IconURL"`
	Color   string `json:"Color"`
	Amount  int    `json:"Amount"`
}

func (s *FragmentService) GetBalances(familyID, childUserID uint) ([]FragmentBalance, error) {
	types, err := s.repo.ListTypes(familyID)
	if err != nil {
		return nil, err
	}
	balances, err := s.repo.GetBalances(familyID, childUserID)
	if err != nil {
		return nil, err
	}
	result := make([]FragmentBalance, 0, len(types))
	for _, t := range types {
		result = append(result, FragmentBalance{
			TypeID:  t.ID,
			Name:    t.Name,
			Icon:    t.Icon,
			IconURL: t.IconURL,
			Color:   t.Color,
			Amount:  balances[t.ID],
		})
	}
	return result, nil
}

func (s *FragmentService) GetLogs(familyID, childUserID, typeID uint, limit int) ([]model.FragmentLog, error) {
	return s.repo.ListLogs(familyID, childUserID, typeID, limit)
}

// AwardManual 手动发放碎片（admin 操作）
func (s *FragmentService) AwardManual(familyID, adminID, childUserID, fragmentTypeID uint, amount int, note string) (*model.FragmentLog, error) {
	if amount <= 0 {
		return nil, errors.New("数量必须大于 0")
	}

	// 校验碎片类型
	ft, err := s.repo.FindTypeByID(familyID, fragmentTypeID)
	if err != nil || ft == nil {
		return nil, errors.New("碎片类型不存在")
	}

	// 校验孩子属于同一家庭
	// 这里需要 userRepo 检查，或者由 Handler 层保证
	// 简单起见，靠 Handler 传参时校验

	log := &model.FragmentLog{
		FamilyID:       familyID,
		ChildUserID:    childUserID,
		FragmentTypeID: fragmentTypeID,
		Amount:         amount,   // 正数
		SourceType:     "manual", // 手动发放
		SourceID:       adminID,  // 记录操作人
		Note:           note,
	}
	if err := s.repo.CreateLog(log); err != nil {
		return nil, err
	}
	return log, nil
}
