package dao

import (
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/util/random"
	"strconv"
	"testing"
	"time"
)

func TestCreate(t *testing.T) {
	userInfo := &model.UserInfo{
		Uuid:      "U" + strconv.Itoa(random.GetRandomInt(11)),
		Nickname:  "apylee",
		Telephone: "18032353212",
		Email:     "1212312312@qq.com",
		Password:  "123456",
		CreatedAt: time.Now(),
		IsAdmin:   1,
	}
	tx := dao.GormDB.Begin()
	defer tx.Rollback()
	if err := tx.Create(userInfo).Error; err != nil {
		t.Fatal(err)
	}
}
