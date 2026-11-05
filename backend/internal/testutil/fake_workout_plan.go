package testutil

import (
	"errors"

	"family-planner/backend/internal/model"
)

// FakeWorkoutPlanRepo 模拟 WorkoutPlanRepository
type FakeWorkoutPlanRepo struct {
	Plans      map[uint]*model.WorkoutPlan
	Items      map[uint]*model.WorkoutPlanItem
	NextPlanID uint
	NextItemID uint
}

func NewFakeWorkoutPlanRepo() *FakeWorkoutPlanRepo {
	return &FakeWorkoutPlanRepo{
		Plans:      make(map[uint]*model.WorkoutPlan),
		Items:      make(map[uint]*model.WorkoutPlanItem),
		NextPlanID: 1,
		NextItemID: 1,
	}
}

func (f *FakeWorkoutPlanRepo) Create(plan *model.WorkoutPlan) error {
	plan.ID = f.NextPlanID
	f.NextPlanID++
	f.Plans[plan.ID] = plan
	return nil
}

func (f *FakeWorkoutPlanRepo) FindByID(familyID, id uint) (*model.WorkoutPlan, error) {
	p, ok := f.Plans[id]
	if !ok || p.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	// 挂载 items
	p.Items = nil
	for _, item := range f.Items {
		if item.PlanID == id {
			p.Items = append(p.Items, *item)
		}
	}
	return p, nil
}

func (f *FakeWorkoutPlanRepo) FindByUser(familyID, userID uint, includeInactive bool) ([]model.WorkoutPlan, error) {
	var res []model.WorkoutPlan
	for _, p := range f.Plans {
		if p.FamilyID != familyID {
			continue
		}
		if userID > 0 && p.UserID != userID {
			continue
		}
		if !includeInactive && !p.Active {
			continue
		}
		// 填充 items
		pCopy := *p
		pCopy.Items = nil
		for _, item := range f.Items {
			if item.PlanID == p.ID {
				pCopy.Items = append(pCopy.Items, *item)
			}
		}
		res = append(res, pCopy)
	}
	return res, nil
}

func (f *FakeWorkoutPlanRepo) Update(plan *model.WorkoutPlan) error {
	f.Plans[plan.ID] = plan
	return nil
}

func (f *FakeWorkoutPlanRepo) SoftDelete(familyID, id uint) error {
	delete(f.Plans, id)
	return nil
}

func (f *FakeWorkoutPlanRepo) CreateItem(item *model.WorkoutPlanItem) error {
	item.ID = f.NextItemID
	f.NextItemID++
	f.Items[item.ID] = item
	return nil
}

func (f *FakeWorkoutPlanRepo) UpdateItem(item *model.WorkoutPlanItem) error {
	f.Items[item.ID] = item
	return nil
}

func (f *FakeWorkoutPlanRepo) SoftDeleteItem(familyID, itemID uint) error {
	delete(f.Items, itemID)
	return nil
}

func (f *FakeWorkoutPlanRepo) FindItemsByPlan(planID uint) ([]model.WorkoutPlanItem, error) {
	var res []model.WorkoutPlanItem
	for _, item := range f.Items {
		if item.PlanID == planID {
			res = append(res, *item)
		}
	}
	return res, nil
}

func (f *FakeWorkoutPlanRepo) SoftDeleteItemsNotIn(familyID, planID uint, keepIDs []uint) error {
	keepMap := make(map[uint]bool)
	for _, id := range keepIDs {
		keepMap[id] = true
	}
	for id, item := range f.Items {
		if item.PlanID == planID && !keepMap[id] {
			delete(f.Items, id)
		}
	}
	return nil
}

func (f *FakeWorkoutPlanRepo) UpdateItemSortOrder(itemID uint, sortOrder int) error {
	if item, ok := f.Items[itemID]; ok {
		item.SortOrder = sortOrder
	}
	return nil
}

func (r *FakeWorkoutPlanRepo) FindItemByID(familyID, itemID uint) (*model.WorkoutPlanItem, error) {
	return nil, nil
}

func (r *FakeWorkoutPlanRepo) BatchUpdateItems(items []*model.WorkoutPlanItem) error {
	return nil
}
