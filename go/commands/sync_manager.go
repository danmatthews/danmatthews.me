package commands

import (
	"app/models"
	"app/services"
	"context"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
)

type SyncManager struct{}

func (*SyncManager) Name() string { return "manage:sync" }
func (*SyncManager) Description() string {
	return "Create, rotate or disable the manager using MANAGE_PASSWORD"
}
func (*SyncManager) Run(ctx context.Context, c *console.Console) error {
	password := services.From(ctx).ManagePassword
	user, err := model.Query[models.User]().Where("email", "=", "dan@danmatthews.me").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if password == "" {
		if err == nil {
			if err = model.Delete(ctx, &user); err != nil {
				return err
			}
		}
		c.Info("Management login disabled.")
		return nil
	}
	if err == nil && hash.Check(password, user.Password) {
		return nil
	}
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	if user.ID == 0 {
		user = models.User{Name: "Dan Matthews", Email: "dan@danmatthews.me", Password: passwordHash}
		err = model.Create(ctx, &user)
	} else {
		err = model.Update(ctx, &user, db.Values{"password": passwordHash, "remember_token": nil})
	}
	if err == nil {
		c.Info("Management password synchronized.")
	}
	return err
}
