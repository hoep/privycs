package config

import "fmt"

// GetDatabaseURL returns the database connection URL
func (c *Config) GetDatabaseURL() string {
	if c.Database.Password != "" {
		return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
			c.Database.Username, c.Database.Password, c.Database.Host,
			c.Database.Port, c.Database.Database, c.Database.SSLMode)
	}
	return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=%s",
		c.Database.Username, c.Database.Host, c.Database.Port,
		c.Database.Database, c.Database.SSLMode)
}

// GetCacheURL returns the cache connection URL
func (c *Config) GetCacheURL() string {
	if c.Cache.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d", c.Cache.Password, c.Cache.Host, c.Cache.Port, c.Cache.Database)
	}
	return fmt.Sprintf("redis://%s:%d/%d", c.Cache.Host, c.Cache.Port, c.Cache.Database)
}

// IsProduction returns true if environment is production
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if environment is development
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// GetListenAddress returns the complete listen address
func (c *Config) GetListenAddress() string {
	if c.Server.ListenAddress != "" {
		return c.Server.ListenAddress
	}
	return fmt.Sprintf(":%d", c.Server.Port)
}
