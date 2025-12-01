// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"mcp-zero-test/internal/service"
	"mcp-zero-test/internal/svc"
	"mcp-zero-test/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PostApiUserRegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPostApiUserRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PostApiUserRegisterLogic {
	return &PostApiUserRegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PostApiUserRegisterLogic) PostApiUserRegister(req *types.PostApiUserRegisterHandlerRequest) (resp *types.PostApiUserRegisterHandlerResponse, err error) {
	// 创建用户服务
	userService := service.NewUserService(l.svcCtx.DB, l.Logger)

	// 创建用户
	user, coupons, err := userService.CreateUser(req.Phone, req.Password)
	if err != nil {
		l.Error("用户注册失败: %v", err)

		// 根据错误类型返回相应的错误码
		if err.Error() == "手机号格式不正确" {
			return &types.PostApiUserRegisterHandlerResponse{
				Code:    400,
				Message: "手机号格式不正确",
			}, nil
		} else if err.Error() == "密码必须包含大小写字母和数字，长度8-20位" {
			return &types.PostApiUserRegisterHandlerResponse{
				Code:    400,
				Message: "密码必须包含大小写字母和数字，长度8-20位",
			}, nil
		} else if err.Error() == "手机号已存在" {
			return &types.PostApiUserRegisterHandlerResponse{
				Code:    10001,
				Message: "手机号已存在",
			}, nil
		} else {
			return &types.PostApiUserRegisterHandlerResponse{
				Code:    500,
				Message: "系统错误",
			}, nil
		}
	}

	// 转换优惠券数据
	var couponResponses []types.Coupon
	for _, coupon := range coupons {
		couponResponses = append(couponResponses, types.Coupon{
			CouponId:       coupon.Id,
			CouponName:     coupon.CouponName,
			DiscountAmount: int64(coupon.DiscountAmount),
		})
	}

	// 构造响应数据
	var avatarUrl string
	if user.AvatarUrl.Valid {
		avatarUrl = user.AvatarUrl.String
	}

	return &types.PostApiUserRegisterHandlerResponse{
		Code:    200,
		Message: "注册成功",
		Data: types.RegisterResponseData{
			UserId:    user.Id,
			Phone:     user.Phone,
			AvatarUrl: avatarUrl,
			Coupons:   couponResponses,
		},
	}, nil
}
