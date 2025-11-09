package config

type Database struct {
	Type string `toml:"type"`
	DNS  string `toml:"dns"`
}
