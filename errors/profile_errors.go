package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleProfile = 41

var (
	ErrProfileNotFound = errcode.Register(errcode.New(
		ModuleProfile, 1001, "profile",
		"error.profile.not_found", "用户不存在",
		http.StatusNotFound,
	))
	ErrEmailExists = errcode.Register(errcode.New(
		ModuleProfile, 1002, "profile",
		"error.profile.email_exists", "邮箱已存在",
		http.StatusBadRequest,
	))
)
