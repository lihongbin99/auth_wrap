package config

type Protocol struct {
	Name      string `toml:"name"`
	Protocol  string `toml:"protocol"`
	LocalIP   string `toml:"local_ip"`
	LocalPort int    `toml:"local_port"`
	AuthPort  int    `toml:"auth_port"`
}
