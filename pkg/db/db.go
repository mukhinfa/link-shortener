package db

import (
	"github.com/muhinfa/link-shortener/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Db struct {
	*gorm.DB
}

func New(c *configs.DbConfig) *Db {
	db, err := gorm.Open(postgres.Open(c.DSN), &gorm.Config{
		// DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		panic(err)
	}
	return &Db{DB: db}
}
