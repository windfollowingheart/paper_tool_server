package user

import (
	"context"
	"fmt"
	"paper_tool_server/dal/mongo/model"
	"paper_tool_server/dal/mongo/repo"
)

type UserService struct {
	userRepo *repo.UserRepo // 依赖注入仓库
}

func NewUserService() *UserService {
	return &UserService{
		userRepo: repo.GetUserRepo(),
	}
}

// GetUserInfo 获取用户信息（业务逻辑）
func (s *UserService) GetUserInfo(ctx context.Context, recordUUID string) (*model.UserPO, error) {
	// 调用仓库层查询
	userList, err := s.userRepo.GetListByRecordUUID(ctx, recordUUID)
	if err != nil {
		return nil, err
	}
	if len(userList) == 0 {
		return nil, fmt.Errorf("用户不存在")
	}
	return userList[0], nil
}
