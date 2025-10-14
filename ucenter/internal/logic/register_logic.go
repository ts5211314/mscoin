package logic

import (
	"context"
	"errors"
	"mscoin-common/tools"
	"time"

	"grpc-common/ucenter/types/register"

	"ucenter/internal/domain"
	"ucenter/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterByPhoneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	CaptchaDomain *domain.CaptchaDomain
	MemberDomain  *domain.MemberDomain
}

const RegisterCacheKey = "REGISTER:	"

func NewRegisterByPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterByPhoneLogic {
	return &RegisterByPhoneLogic{
		ctx:           ctx,
		svcCtx:        svcCtx,
		Logger:        logx.WithContext(ctx),
		CaptchaDomain: domain.NewCaptchaDomain(),
		MemberDomain:  domain.NewMemberDomain(svcCtx.Db),
	}
}

func (l *RegisterByPhoneLogic) RegisterByPhone(in *register.RegReq) (*register.RegRes, error) {
	// todo: add your logic here and delete this line
	isVerify := l.CaptchaDomain.Verify(
		in.Captcha.Server,
		l.svcCtx.Config.Captcha.Vid,
		l.svcCtx.Config.Captcha.Key,
		in.Captcha.Token,
		2,
		in.Ip)
	if !isVerify {
		return nil, errors.New("人机校验不通过")
	}
	logx.Info("人机校验通过")
	redisValue := ""
	err := l.svcCtx.Cache.GetCtx(context.Background(), RegisterCacheKey+in.Phone, &redisValue)
	if err != nil {
		logx.Info("验证码获取错误")
	}
	if in.Code != redisValue {
		logx.Info("验证码输入错误")
	}

	mem, err := l.MemberDomain.FindByPhone(context.Background(), in.Phone)
	if err != nil {
		logx.Info("服务异常")
	}
	if mem != nil {
		logx.Info("此手机号已经被注册")
	}

	//注册 存入数据库
	err = l.MemberDomain.Register(
		context.Background(),
		in.Phone,
		in.Password,
		in.Username,
		in.Country,
		in.SuperPartner,
		in.Promotion)
	if err != nil {
		return nil, errors.New("注册失败")
	}
	return &register.RegRes{}, nil
}

func (l *RegisterByPhoneLogic) SendCode(in *register.CodeReq) (*register.CodeRes, error) {
	// todo: add your logic here and delete this line
	code := tools.Rand4Num()
	//假设调用短信平台调用验证码发送成功
	go func() {
		logx.Info("调用成功")
	}()

	logx.Infof("验证码为：%s", code)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := l.svcCtx.Cache.SetWithExpireCtx(ctx, RegisterCacheKey+in.Phone, code, 15*time.Minute)

	if err != nil {
		return nil, errors.New("验证码传入Cache失败")
	}

	return &register.CodeRes{}, nil
}
