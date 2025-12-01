package model

import (
	"database/sql"
	"time"
)

type User struct {
	Id        int64          `db:"id"`
	Phone     string         `db:"phone"`
	Password  string         `db:"password"`
	AvatarUrl sql.NullString `db:"avatar_url"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt time.Time      `db:"updated_at"`
}

type Coupon struct {
	Id             int64     `db:"id"`
	UserId         int64     `db:"user_id"`
	CouponName     string    `db:"coupon_name"`
	DiscountAmount int       `db:"discount_amount"`
	Status         int       `db:"status"`
	CreatedAt      time.Time `db:"created_at"`
}