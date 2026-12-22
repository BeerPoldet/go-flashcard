package main

import (
	"fmt"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type config struct {
	Job struct {
		Name           string        `toml:"name" env:"JOB_NAME" env-required:"true"`
		Timeout        time.Duration `toml:"timeout" env:"JOB_TIMEOUT" env-default:"1m"`
		CronExpression string        `toml:"cronExpression" env:"JOB_CRON_EXPRESSION"`
	} `toml:"job"`

	DB struct {
		ConnectionURI string `toml:"connectionURI" env:"DB_CONNECTION_URI"`
	} `toml:"db"`

	Firebase struct {
		ServiceAccountKeyPath string `toml:"serviceAccountKeyPath" env:"FIREBASE_SERVICE_ACCOUNT_KEY_PATH"`
	} `toml:"firebase"`
}

func loadConfig() (*config, error) {
	var cfg config
	if err := cleanenv.ReadConfig("config.worker.toml", &cfg); err != nil {
		return nil, err
	}
	if cfg.Job.Timeout <= 0 {
		return nil, fmt.Errorf("job.timeout or JOB_TIMEOUT must be positive valid duration (>0)")
	}
	return &cfg, nil
}
