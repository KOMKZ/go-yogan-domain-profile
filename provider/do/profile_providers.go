package do

import (
	"github.com/KOMKZ/go-yogan-domain-profile/repository"
	"github.com/KOMKZ/go-yogan-domain-profile/service"
	frameworkauth "github.com/KOMKZ/go-yogan-framework/auth"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func ProvideProfileRepository(i do.Injector) (repository.ProfileRepository, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}
	return repository.NewProfileMySQLRepository(db), nil
}

func ProvideProfileService(i do.Injector) (*service.ProfileService, error) {
	repo, err := do.Invoke[repository.ProfileRepository](i)
	if err != nil {
		return nil, err
	}
	passwordSvc, err := do.Invoke[*frameworkauth.PasswordService](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "profile")
	return service.NewProfileService(repo, passwordSvc, log), nil
}
