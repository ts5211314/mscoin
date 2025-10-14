package handler

import (
	"errors"
	mscoincommon "mscoin-common"
	"mscoin-common/tools"
	"net/http"
	"ucenter-api/internal/logic"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type LoginHandler struct {
	svcCtx *svc.ServiceContext
}

func NewLoginHandler(svcCtx *svc.ServiceContext) *LoginHandler {
	return &LoginHandler{svcCtx}
}
func (h *LoginHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req types.LoginReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	newResult := mscoincommon.NewResult()
	if req.Captcha == nil {
		httpx.OkJsonCtx(r.Context(), w, newResult.Deal(nil, errors.New("人机验证不通过")))
	}
	//需要获取ip
	req.Ip = tools.GetRemoteClientIp(r)
	l := logic.NewLoginLogic(r.Context(), h.svcCtx)
	resp, err := l.Login(&req)
	result := mscoincommon.NewResult().Deal(resp, err)
	httpx.OkJsonCtx(r.Context(), w, result)

}

func (h *LoginHandler) CheckLogin(w http.ResponseWriter, r *http.Request) {

	token := r.Header.Get("x-auth-token")
	l := logic.NewLoginLogic(r.Context(), h.svcCtx)
	resp, err := l.CheckLogin(token)
	result := mscoincommon.NewResult().Deal(resp, err)
	httpx.OkJsonCtx(r.Context(), w, result)
}
