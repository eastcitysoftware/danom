package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/eastcitysoftware/danom/convert"
	"github.com/eastcitysoftware/danom/option"
	"github.com/eastcitysoftware/danom/parse"
	"github.com/eastcitysoftware/danom/result"
)

type serverConfig struct {
	Host           string
	Port           int
	RequestTimeout time.Duration
}

func loadConfig() result.Result[serverConfig, error] {
	rawPort, present := os.LookupEnv("PORT")
	if !present {
		rawPort = "8080"
	}

	port := parse.Int(rawPort).
		Filter(
			func(value int) bool { return value >= 1 && value <= 65535 },
			errors.New("PORT must be between 1 and 65535"),
		)

	rawHost, present := os.LookupEnv("HOST")
	host := option.Of(rawHost, present).
		Map(strings.TrimSpace).
		Filter(func(value string) bool { return value != "" }).
		DefaultValue("127.0.0.1")

	rawTimeout, present := os.LookupEnv("REQUEST_TIMEOUT")
	timeout := convert.Duration(rawTimeout).
		Filter(func(value time.Duration) bool { return value > 0 }).
		DefaultValue(30 * time.Second)

	return port.Map(func(value int) serverConfig {
		return serverConfig{
			Host:           host,
			Port:           value,
			RequestTimeout: timeout,
		}
	})
}

func main() {
	loadConfig().Do(
		func(config serverConfig) {
			fmt.Printf(
				"server: %s:%d (timeout: %s)\n",
				config.Host,
				config.Port,
				config.RequestTimeout,
			)
		},
		func(err error) {
			fmt.Printf("invalid server configuration: %v\n", err)
		},
	)
}
