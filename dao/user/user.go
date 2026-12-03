package user

import (
	"DocMind/common/mysql"
	"DocMind/model"
	"DocMind/utils"
	"gorm.io/gorm"
)

const (
	CodeMsg     = "DocMind验证码如下(验证码仅限于2分钟有效): "
	UserNameMsg = "DocMind的账号如下，请保留好，后续可以用账号进行登录 "
)

// 通过账号进行登录
func IsExistUser(username string) (bool, *model.User) {

	user, err := mysql.GetUserByUsername(username)

	if err == gorm.ErrRecordNotFound || user == nil {
		return false, nil
	}

	return true, user
}

func Register(username, email, password string) (*model.User, bool) {
	if user, err := mysql.InsertUser(&model.User{
		Email:    email,
		Name:     username,
		Username: username,
		Password: utils.MD5(password),
	}); err != nil {
		return nil, false
	} else {
		return user, true
	}
}
