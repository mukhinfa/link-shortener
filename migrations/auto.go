package main

import (
	"github.com/muhinfa/link-shortener/configs"
	"github.com/muhinfa/link-shortener/internal/link"
	"github.com/muhinfa/link-shortener/internal/stat"
	"github.com/muhinfa/link-shortener/internal/user"
	"github.com/muhinfa/link-shortener/pkg/db"
)

func main() {
	conf := configs.LoadConfig()
	db := db.New(&conf.Db)

	if err := db.AutoMigrate(&link.Link{}, &user.User{}, &stat.Stat{}); err != nil {
		panic(err)
	}

}
