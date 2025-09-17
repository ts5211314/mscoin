package domain

import (
	"context"
	"errors"
	"mscoin-common/msdb"
	"mscoin-common/tools"
	"ucenter/internal/dao"
	"ucenter/internal/model"
	"ucenter/internal/repo"

	"github.com/zeromicro/go-zero/core/logx"
)

type MemberDomain struct {
	memberRepo repo.MemberRepo
}

func (c *MemberDomain) FindByPhone(ctx context.Context, phone string) (*model.Member, error) {
	mem, err := c.memberRepo.FindByPhone(ctx, phone)
	if err != nil {
		logx.Error(err)
		return nil, errors.New("数据库异常")
	}

	return mem, nil
}

func (d *MemberDomain) Register(
	ctx context.Context,
	phone string,
	password string,
	username string,
	country string,
	partner string,
	promotion string) error {
	mem := model.NewMember()
	_ = tools.Default(mem)
	slt, pwd := tools.Encode(password, nil)
	mem.Username = username
	mem.Country = country
	mem.Password = pwd
	mem.MobilePhone = phone
	mem.FillSuperPartner(partner)
	mem.PromotionCode = promotion
	mem.MemberLevel = model.GENERAL
	mem.Salt = slt
	mem.Avatar = "https://mszlu.oss-cn-beijing.aliyuncs.com/mscoin/defaultavatar.png"
	err := d.memberRepo.Save(ctx, mem)
	if err != nil {
		logx.Info("数据库异常")
	}
	return nil
}

func (d *MemberDomain) UpdateLoginCount(ctx context.Context, id int64, step int) {
	d.memberRepo.UpdateLoginCount(ctx, id, step)
}
func NewMemberDomain(db *msdb.MsDB) *MemberDomain {
	return &MemberDomain{
		memberRepo: dao.NewMmberDao(db),
	}
}
