package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadServerGlobalConfig(t *testing.T) {
	os.Setenv("DEBUG_CONFIG_PATH", "../../conf/config.test.yaml")
	os.Setenv("MY_SERVICE_ENV", "test")
	err := LoadServerGlobalConfig()
	assert.NoError(t, err)
	config := GetServerGlobalConfig()
	assert.NotNil(t, config)
	assert.NotNil(t, config.MongoDBConfig)
}
