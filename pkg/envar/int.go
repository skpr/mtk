package envar

import (
	"os"
	"strconv"
)

// GetIntWithFallback returns the value of the environment variable with a fallback if not found.
func GetIntWithFallback(value int, keys ...string) int {
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			v, err := strconv.Atoi(value)
			if err != nil {
				panic(err)
			}

			return v
		}
	}

	return value
}

// GetInt32WithFallback returns the value of the environment variable as an int32 with a fallback if not found.
func GetInt32WithFallback(value int32, keys ...string) int32 {
	for _, key := range keys {
		if value, ok := os.LookupEnv(key); ok {
			v, err := strconv.ParseInt(value, 10, 32)
			if err != nil {
				panic(err)
			}

			return int32(v)
		}
	}

	return value
}
