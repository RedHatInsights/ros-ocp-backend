package config

import (
	"fmt"
	"os"

	"github.com/mitchellh/mapstructure"
	"github.com/spf13/viper"

	clowder "github.com/redhatinsights/app-common-go/pkg/api/v1"
)

// Config holds ROBNE service settings (Unleash client).
type Config struct {
	ServiceName              string `mapstructure:"SERVICE_NAME"`
	UnleashClientAccessToken string
	UnleashHostname          string
	UnleashPort              int
	UnleashScheme            string
	UnleashFullURL           string
}

var cfg *Config

func initConfig() {
	cfg = &Config{}
	viper.AutomaticEnv()

	if clowder.IsClowderEnabled() {
		c := clowder.LoadedConfig
		if c.FeatureFlags != nil {
			if c.FeatureFlags.ClientAccessToken != nil {
				viper.SetDefault("UnleashClientAccessToken", *c.FeatureFlags.ClientAccessToken)
			}
			viper.SetDefault("UnleashHostname", c.FeatureFlags.Hostname)
			viper.SetDefault("UnleashScheme", string(c.FeatureFlags.Scheme))
			viper.SetDefault("UnleashPort", c.FeatureFlags.Port)
			viper.SetDefault("UnleashFullURL", unleashURLFromViper())
		}
	} else {
		viper.SetDefault("UnleashClientAccessToken", "rosocp:dev.token")
		viper.SetDefault("UnleashHostname", "localhost")
		viper.SetDefault("UnleashScheme", "http")
		viper.SetDefault("UnleashPort", 3063)
		viper.SetDefault("UnleashFullURL", unleashURLFromViper())
	}

	viper.SetDefault("SERVICE_NAME", "robne")

	envKeysMap := &map[string]interface{}{}
	if err := mapstructure.Decode(cfg, envKeysMap); err != nil {
		fmt.Println(err)
	}
	for k := range *envKeysMap {
		if bindErr := viper.BindEnv(k); bindErr != nil {
			fmt.Println(bindErr)
		}
	}

	if err := viper.Unmarshal(cfg); err != nil {
		fmt.Println("robne config: unmarshal failed:", err)
		os.Exit(1)
	}
}

func unleashURLFromViper() string {
	return fmt.Sprintf(
		"%s://%s:%d/api/",
		viper.GetString("UnleashScheme"),
		viper.GetString("UnleashHostname"),
		viper.GetInt("UnleashPort"),
	)
}

func GetConfig() *Config {
	if cfg == nil {
		initConfig()
	}
	return cfg
}
