package env

import (
	"fmt"
	"os"
	"strconv"
)

func GetStringValue(key, defaultValue string) string {
	value, exists := os.LookupEnv(key)
	fmt.Println(exists)
	if !exists {
		return defaultValue
	}
	return value
}

func GetIntValue(key string, defaultValue int) int {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

func GetBoolValue(key string, defaultValue bool) bool {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return boolValue
}
