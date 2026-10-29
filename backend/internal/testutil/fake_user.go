package testutil

import (
	"errors"

	"family-planner/backend/internal/model"
)

type FakeUserRepo struct {
	Users map[uint]*model.User
}

func NewFakeUserRepo() *FakeUserRepo {
	return &FakeUserRepo{Users: make(map[uint]*model.User)}
}

func (f *FakeUserRepo) Create(u *model.User) error { f.Users[u.ID] = u; return nil }

func (f *FakeUserRepo) FindByUsername(username string) (*model.User, error) {
	for _, u := range f.Users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (f *FakeUserRepo) FindByID(id uint) (*model.User, error) {
	if u, ok := f.Users[id]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}

func (f *FakeUserRepo) FindByFamily(familyID uint, roleFilter string) ([]model.User, error) {
	return nil, nil
}

func (f *FakeUserRepo) Update(u *model.User) error { f.Users[u.ID] = u; return nil }

func (f *FakeUserRepo) Delete(id uint) error { delete(f.Users, id); return nil }
