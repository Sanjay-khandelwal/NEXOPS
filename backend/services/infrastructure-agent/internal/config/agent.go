package config

type Agent struct {
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
}

type Logging struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type Monitoring struct {
	Enabled            bool   `yaml:"enabled"`
	CollectionInterval string `yaml:"collection_interval"`
}
type Discovery struct {
	Enabled         bool   `yaml:"enabled"`
	RefreshInterval string `yaml:"refresh_interval"`
}

type Docker struct {
	Socket     string `yaml:"socket"`
	APIVersion string `yaml:"api_version"`
	Discovery  `yaml:"discovery"`
}

type Config struct {
	Agent      Agent      `yaml:"agent"`
	Logging    Logging    `yaml:"logging"`
	Monitoring Monitoring `yaml:"monitoring"`
	Docker     Docker     `yaml:"docker"`
}
