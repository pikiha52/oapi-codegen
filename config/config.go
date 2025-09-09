package config

type Config struct {
	Server Server `yaml:"server"`
	Otel   Otel   `yaml:"otel"`
}

type Server struct {
	AppName string `yaml:"appName"`
	Port    string `yaml:"port"`
}

type Otel struct {
	Uri         string `yaml:"uri"`
	ServiceName string `yaml:"serviceName"`
}
