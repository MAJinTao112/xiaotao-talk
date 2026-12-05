package dao

import (
	"fmt"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
)

func TestCreate(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("disposable-test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixNano()
	user := &model.UserInfo{
		Uuid: fmt.Sprintf("U%019d", now), Nickname: "Test user",
		Telephone: fmt.Sprintf("199%08d", now%100000000), Password: string(hash),
	}
	tx := dao.GormDB.Begin()
	defer tx.Rollback()
	if err := tx.Create(user).Error; err != nil {
		t.Fatal(err)
	}
}
