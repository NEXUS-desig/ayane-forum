package db

import (
	"gorm.io/gorm"

	"forum/internal/model"
)

// EnsureUserEmailIndex replaces the legacy UNIQUE index on users.email with a
// normal index. Users without an email all store "" (the admin included), so a
// unique index makes normal registration fail with a duplicate-key error.
// Uniqueness for non-empty emails is enforced by the auth service.
func EnsureUserEmailIndex(db *gorm.DB) error {
	type indexRow struct {
		KeyName   string `gorm:"column:Key_name"`
		NonUnique int    `gorm:"column:Non_unique"`
	}
	var rows []indexRow
	if err := db.Raw("SHOW INDEX FROM `users` WHERE Key_name = 'idx_users_email'").Scan(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 || rows[0].NonUnique == 1 {
		return nil
	}
	if err := db.Migrator().DropIndex(&model.User{}, "idx_users_email"); err != nil {
		return err
	}
	return db.Exec("CREATE INDEX idx_users_email ON `users`(`email`)").Error
}
