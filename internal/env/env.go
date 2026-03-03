package env

import (
	"os"
	"strconv"
)

// GetEnvString returns the value of the environment variable with the given key,
// or the default value if the environment variable is not set.
func GetEnvString(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return defaultValue
}

// GetEnvInt returns the value of the environment variable with the given key,
// or the default value if the environment variable is not set.
func GetEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}

	return defaultValue
}
