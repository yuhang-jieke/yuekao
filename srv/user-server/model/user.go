package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `gorm:"type:varchar(30);comment:姓名"`
	Password string `gorm:"type:varchar(32);comment:密码"`
}

func (u *User) FindName(db *gorm.DB, name string) error {
	return db.Where("name=?", name).First(&u).Error
}

type GetTitle struct {
	gorm.Model
	Content string `gorm:"type:varchar(100);comment:标题"`
}

func (t *GetTitle) CreateTitle(db *gorm.DB) error {
	return db.Create(&t).Error
}
