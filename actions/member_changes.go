package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type MemberChange struct {
	Role     models.Role      `json:"role"`
	Sections []models.Section `json:"sections"`
}

func (f *MemberChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.GrantableRoles...)),
		rule.Field(&f.Sections, rule.Each(rule.In(MemberSections...))),
	)
}

func ChangeMember(ctx context.Context, accountID, id int64, f MemberChange) error {
	m, err := Find[models.Membership](ctx, accountID, id)
	if err != nil {
		return err
	}
	if m.Role == models.RoleOwner {
		return ErrMemberNotFound
	}
	sections, err := MemberSectionsFor(f.Role, f.Sections)
	if err != nil {
		return err
	}
	return model.Update(ctx, &m, db.Values{"role": f.Role, "sections": sections})
}

func RemoveMember(ctx context.Context, accountID, id int64) error {
	m, err := Find[models.Membership](ctx, accountID, id)
	if err != nil {
		return err
	}
	if m.Role == models.RoleOwner {
		return ErrMemberNotFound
	}
	_, err = RemoveMembership(ctx, m)
	return err
}
