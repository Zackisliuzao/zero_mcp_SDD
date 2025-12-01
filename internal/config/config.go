// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import "github.com/zeromicro/go-zero/rest"

type MySQLConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Database string
	Charset  string
	ParseTime bool
	Loc      string
}

type Config struct {
	rest.RestConf
	MySQL MySQLConfig
}
