package mysql

type Config struct {
	Host         string
	Port         string
	Username     string
	Password     string
	Database     string
	MaxIdleConns int
	MaxOpenConns int
}

func (c *Config) DSN() string {
	return c.Username + ":" + c.Password + "@(" + c.Host + ":" + c.Port + ")/" + c.Database + "?charset=utf8mb4&parseTime=True&loc=Local"
}
