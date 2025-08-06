package config

// Auth auth
type Auth struct {
	AccessSecret string
	AccessExpire int64
}

// Redis ...
type Redis struct {
	Host string
	Pwd  string `json:",optional"`
	DB   int    `json:",optional"`
	TLS  bool   `json:",optional"`
}

// Postgres ...
type Postgres struct {
	Dsn string
}
