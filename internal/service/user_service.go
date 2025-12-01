package service

import (
	"crypto/md5"
	"fmt"
	"regexp"
	"time"

	"mcp-zero-test/internal/db"
	"mcp-zero-test/internal/model"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type UserService struct {
	db  *db.DB
	log logx.Logger
}

func NewUserService(db *db.DB, logger logx.Logger) *UserService {
	return &UserService{
		db:  db,
		log: logger,
	}
}

// 验证中国大陆手机号
func (us *UserService) validatePhone(phone string) bool {
	pattern := `^1[3-9]\d{9}$`
	matched, _ := regexp.MatchString(pattern, phone)
	return matched
}

// 验证密码：8-20位，必须包含大小写字母和数字
func (us *UserService) validatePassword(password string) bool {
	if len(password) < 8 || len(password) > 20 {
		return false
	}

	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasNumber := regexp.MustCompile(`\d`).MatchString(password)

	return hasLower && hasUpper && hasNumber
}

// MD5 加密密码
func (us *UserService) encryptPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return fmt.Sprintf("%x", hash)
}

// 生成默认头像URL
func (us *UserService) generateDefaultAvatar(userId int64) string {
	return fmt.Sprintf("https://api.dicebear.com/7.x/avataaars/svg?seed=%d", userId)
}

// 检查手机号是否已存在
func (us *UserService) checkPhoneExists(phone string) (bool, error) {
	var count int
	err := us.db.QueryRow(&count, "SELECT COUNT(*) FROM users WHERE phone = ?", phone)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// 创建用户
func (us *UserService) CreateUser(phone, password string) (*model.User, []model.Coupon, error) {
	// 验证手机号
	if !us.validatePhone(phone) {
		return nil, nil, fmt.Errorf("手机号格式不正确")
	}

	// 验证密码
	if !us.validatePassword(password) {
		return nil, nil, fmt.Errorf("密码必须包含大小写字母和数字，长度8-20位")
	}

	// 检查手机号是否已存在
	exists, err := us.checkPhoneExists(phone)
	if err != nil {
		us.log.Error("检查手机号是否存在失败: %v", err)
		return nil, nil, fmt.Errorf("系统错误")
	}
	if exists {
		return nil, nil, fmt.Errorf("手机号已存在")
	}

	// 开始事务
	err = us.db.Transact(func(session sqlx.Session) error {
		// 插入用户
		encryptedPassword := us.encryptPassword(password)

		result, err := session.Exec("INSERT INTO users (phone, password, avatar_url, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
			phone, encryptedPassword, "", time.Now(), time.Now())
		if err != nil {
			return err
		}

		userId, err := result.LastInsertId()
		if err != nil {
			return err
		}

		// 生成默认头像URL并更新
		avatarUrl := us.generateDefaultAvatar(userId)
		_, err = session.Exec("UPDATE users SET avatar_url = ? WHERE id = ?", avatarUrl, userId)
		if err != nil {
			return err
		}

		// 创建新手优惠券
		coupons := us.generateNewUserCoupons(userId)
		for _, coupon := range coupons {
			_, err = session.Exec("INSERT INTO coupons (user_id, coupon_name, discount_amount, status, created_at) VALUES (?, ?, ?, ?, ?)",
				coupon.UserId, coupon.CouponName, coupon.DiscountAmount, coupon.Status, coupon.CreatedAt)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		us.log.Error("创建用户失败: %v", err)
		return nil, nil, fmt.Errorf("创建用户失败")
	}

	// 查询新创建的用户
	user := &model.User{}
	err = us.db.QueryRow(user, "SELECT id, phone, password, avatar_url, created_at, updated_at FROM users WHERE phone = ?", phone)
	if err != nil {
		us.log.Error("查询用户失败: %v", err)
		return nil, nil, fmt.Errorf("查询用户失败")
	}

	// 查询用户的优惠券
	var coupons []model.Coupon
	err = us.db.QueryRows(&coupons, "SELECT id, user_id, coupon_name, discount_amount, status, created_at FROM coupons WHERE user_id = ?", user.Id)
	if err != nil {
		us.log.Error("查询优惠券失败: %v", err)
		return nil, nil, fmt.Errorf("查询优惠券失败")
	}

	return user, coupons, nil
}

// 生成新手优惠券
func (us *UserService) generateNewUserCoupons(userId int64) []model.Coupon {
	return []model.Coupon{
		{
			UserId:         userId,
			CouponName:     "新手专享10元优惠券",
			DiscountAmount: 1000, // 分为单位
			Status:         0,     // 0: 未使用
			CreatedAt:      time.Now(),
		},
		{
			UserId:         userId,
			CouponName:     "注册礼包20元优惠券",
			DiscountAmount: 2000, // 分为单位
			Status:         0,     // 0: 未使用
			CreatedAt:      time.Now(),
		},
	}
}