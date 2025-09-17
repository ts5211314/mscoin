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
	MemberRepo repo.MemberRepo
}

func (c *MemberDomain) FindByPhone(ctx context.Context, phone string) (*model.Member, error) {
	mem, err := c.MemberRepo.FindByPhone(ctx, phone)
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
	err := d.MemberRepo.Save(ctx, mem)
	if err != nil {
		logx.Info("数据库异常")
	}
	return nil
}
func NewMemberDomain(db *msdb.MsDB) *MemberDomain {
	return &MemberDomain{
		MemberRepo: dao.NewMmberDao(db),
	}
}
