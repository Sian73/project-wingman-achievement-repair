package main

import "fmt"

func tr(key string, args ...any) string {
	value, ok := localeStrings[key]
	if !ok {
		value = key
	}
	if len(args) == 0 {
		return value
	}
	return fmt.Sprintf(value, args...)
}
