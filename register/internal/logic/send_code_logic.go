package logic

import (
	"context"

	"grpc-common/ucenter/types/register"
	"ucenter/api/register/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendCodeLogic) SendCode(in *register.CodeReq) (*register.CodeRes, error) {
	// todo: add your logic here and delete this line

	return &register.CodeRes{}, nil
}
