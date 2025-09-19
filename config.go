package main

import (
	"os"

	"github.com/spf13/viper"

	"go.bug.st/serial"
)

type configDevice struct {
	Path string
	Mode *serial.Mode
}

type configBroker struct {
	URL      string
	Username string
	Password string
}

type config struct {
	Device *configDevice

	Broker *configBroker
}

func loadConfig() (*config, error) {
	vpr := viper.GetViper()
	vpr.SetConfigName("ec2mqtt")
	vpr.AddConfigPath("/etc/ec2mqtt/")
	vpr.AddConfigPath("$HOME/.ec2mqtt")
	vpr.AddConfigPath(".")
	if len(os.Args) > 1 {
		vpr.SetConfigFile(os.Args[1])
	}

	err := vpr.ReadInConfig()
	if err != nil {
		return nil, err
	}

	var cfg config
	err = vpr.UnmarshalExact(&cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
