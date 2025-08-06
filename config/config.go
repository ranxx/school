package config

import (
	"flag"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

var conf *Config = new(Config)

// Config 配置
type Config struct {
	Addr              string        `json:"addr" yaml:"addr"`
	DetailCountDomain string        `json:"detailCountDomain" yaml:"detailCountDomain"`
	DouyinDomains     []string      `json:"douyinDomains" yaml:"douyinDomains"`
	XhsDomains        []string      `json:"xhsDomains" yaml:"xhsDomains"`
	Jwt               Jwt           `json:"jwt" yaml:"jwt"`
	Sqlite            Sqlite        `json:"sqlite" yaml:"sqlite"`
	Mysql             Mysql         `json:"mysql" yaml:"mysql"`
	Redis             Redis         `json:"redis" yaml:"redis"`
	Docs              Docs          `json:"docs" yaml:"docs"`
	InternalToken     InternalToken `json:"-" yaml:"-"`
	Static            Static        `json:"static" yaml:"static"`
	Tax               Tax           `json:"tax" yaml:"tax"`
}

// Tax tax
type Tax struct {
	Tax int64 `json:"tax" yaml:"tax"`
}

// Static static
type Static struct {
	Dir  string `json:"dir" yaml:"dir"`
	Host string `json:"host" yaml:"host"`
}

// InternalToken internal
type InternalToken struct {
	ID     int64
	Token  string
	Email  string
	Passwd string
}

// Jwt jwt
type Jwt struct {
	Token   string `json:"token" yaml:"token"`
	Expired int    `json:"expired" yaml:"expired"`
}

// Mysql ...
type Mysql struct {
	Dsn string `json:"dsn" yaml:"dsn"`
}

// Sqlite ...
type Sqlite struct {
	Db     string `json:"db" yaml:"db"`
	DBFile string `json:"-" yaml:"-"`
}

// Docs docs
type Docs struct {
	Host string `json:"host" yaml:"host"`
}

// ImportTemplate template
type ImportTemplate struct {
	Attribute string `json:"attribute" yaml:"attribute"`
	Device    string `json:"device" yaml:"device"`
}

// GetConf ...
func GetConf() *Config {
	return conf
}

// GetLogio ...
func GetLogio() io.Writer {
	return os.Stdout
}

// Init ...
func Init(path string) {
	flag.Parse()
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if err = yaml.Unmarshal(data, conf); err != nil {
		panic(err)
	}

	dbNames := strings.Split(conf.Sqlite.Db, "?")
	if len(dbNames) >= 2 {
		conf.Sqlite.DBFile = dbNames[0]
	}

	conf.InternalToken = InternalToken{
		ID:     0,
		Token:  "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIwMzE3ODgxMjMsImlkIjoiMiJ9.LtYG7zvgDKuxSPF7ikN2BooSUNdAdbegaDN3QblKMik",
		Email:  "internal",
		Passwd: "internal@admin",
	}
}
