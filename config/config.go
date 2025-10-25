package config

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/spf13/viper"
)

type (
	Config struct {
		// Note: The mapstructure:",squash" tag ensures that nested fields are treated as top-level environment variables.
		Example ExampleConfig `mapstructure:",squash"`
	}

	ExampleConfig struct {
		Some int `mapstructure:"SOME"`
	}
)

type ConfigOption struct {
	// TODO: impl config here
}

var (
	_once   sync.Once
	_config = &Config{
		Example: ExampleConfig{
			Some: 42,
		},
	}
)

func NewConfig(configOption *ConfigOption) *Config {
	_once.Do(func() {
		// Automatically override default values with environment variables
		viper.AutomaticEnv()

		fmt.Println("======================================================")

		// Bind every leaf key in Config to env
		BindEnvsFromStruct("", _config)

		if err := viper.ReadInConfig(); err != nil {
			fmt.Printf("Warning: unable to read config file: %v\n", err)
		}

		// Unmarshal the configuration into the Config struct
		if err := viper.Unmarshal(&_config); err != nil {
			panic(fmt.Errorf("unable to decode into struct: %v", err))
		}

		fmt.Println("Config loaded successfully")
		fmt.Println("======================================================")
		fmt.Printf("[Loaded] Config: %+v\n", _config)
		fmt.Println("======================================================")
	})

	return _config
}

// BindEnvsFromStruct binds environment variables for all fields in the given struct using viper.
// It recursively traverses nested structs and binds each field's mapstructure tag as the env key.
func BindEnvsFromStruct(prefix string, s any) {
	// Use reflection to traverse struct fields
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("mapstructure")
		if tag == "" || tag == ",squash" {
			// If squash, recurse into nested struct
			BindEnvsFromStruct(prefix, val.Field(i).Interface())
			continue
		}
		// Compose env key
		envKey := tag
		if prefix != "" {
			envKey = prefix + "_" + envKey
		}
		if err := viper.BindEnv(envKey); err != nil {
			panic(fmt.Sprintf("Failed to bind environment variable %s: %v", envKey, err))
		}
	}
}
