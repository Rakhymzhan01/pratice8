package service

import (
	"errors"
	"practice-8/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// ----- GetUserByID -----

func TestGetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().GetUserByID(1).Return(user, nil)

	result, err := userService.GetUserByID(1)
	assert.NoError(t, err)
	assert.Equal(t, user, result)
}

// ----- CreateUser -----

func TestCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().CreateUser(user).Return(nil)

	err := userService.CreateUser(user)
	assert.NoError(t, err)
}

// ----- RegisterUser -----

func TestRegisterUser_UserAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	existing := &repository.User{ID: 2, Name: "Existing", Email: "test@test.com"}
	mockRepo.EXPECT().GetByEmail("test@test.com").Return(existing, nil)

	err := svc.RegisterUser(&repository.User{Name: "New"}, "test@test.com")
	assert.EqualError(t, err, "user with this email already exists")
}

func TestRegisterUser_NewUserSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	newUser := &repository.User{ID: 3, Name: "New User", Email: "new@test.com"}
	mockRepo.EXPECT().GetByEmail("new@test.com").Return(nil, nil)
	mockRepo.EXPECT().CreateUser(newUser).Return(nil)

	err := svc.RegisterUser(newUser, "new@test.com")
	assert.NoError(t, err)
}

func TestRegisterUser_RepoErrorOnGetByEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	mockRepo.EXPECT().GetByEmail("bad@test.com").Return(nil, errors.New("db error"))

	err := svc.RegisterUser(&repository.User{Name: "User"}, "bad@test.com")
	assert.EqualError(t, err, "error getting user with this email")
}

func TestRegisterUser_RepoErrorOnCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	newUser := &repository.User{ID: 5, Name: "New", Email: "new2@test.com"}
	mockRepo.EXPECT().GetByEmail("new2@test.com").Return(nil, nil)
	mockRepo.EXPECT().CreateUser(newUser).Return(errors.New("insert failed"))

	err := svc.RegisterUser(newUser, "new2@test.com")
	assert.EqualError(t, err, "insert failed")
}

// ----- UpdateUserName -----

func TestUpdateUserName_EmptyName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	err := svc.UpdateUserName(1, "")
	assert.EqualError(t, err, "name cannot be empty")
}

func TestUpdateUserName_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	mockRepo.EXPECT().GetUserByID(99).Return(nil, errors.New("not found"))

	err := svc.UpdateUserName(99, "NewName")
	assert.EqualError(t, err, "not found")
}

func TestUpdateUserName_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	user := &repository.User{ID: 2, Name: "OldName"}
	mockRepo.EXPECT().GetUserByID(2).Return(user, nil)
	mockRepo.EXPECT().UpdateUser(gomock.AssignableToTypeOf(&repository.User{})).DoAndReturn(
		func(u *repository.User) error {
			assert.Equal(t, "NewName", u.Name) // verify name was actually changed
			return nil
		},
	)

	err := svc.UpdateUserName(2, "NewName")
	assert.NoError(t, err)
}

func TestUpdateUserName_UpdateUserFails(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	user := &repository.User{ID: 3, Name: "OldName"}
	mockRepo.EXPECT().GetUserByID(3).Return(user, nil)
	mockRepo.EXPECT().UpdateUser(gomock.AssignableToTypeOf(&repository.User{})).Return(errors.New("update failed"))

	err := svc.UpdateUserName(3, "NewName")
	assert.EqualError(t, err, "update failed")
}

// ----- DeleteUser -----

func TestDeleteUser_AttemptDeleteAdmin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	err := svc.DeleteUser(1)
	assert.EqualError(t, err, "it is not allowed to delete admin user")
}

func TestDeleteUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	mockRepo.EXPECT().DeleteUser(2).Return(nil)

	err := svc.DeleteUser(2)
	assert.NoError(t, err)
}

func TestDeleteUser_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	svc := NewUserService(mockRepo)

	mockRepo.EXPECT().DeleteUser(5).Return(errors.New("delete failed"))

	err := svc.DeleteUser(5)
	assert.EqualError(t, err, "delete failed")
}
