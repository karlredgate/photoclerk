//go:build !windows
package main

import (
    "fmt"
    "os"
)

func homedir() (string, error) {
    val, ok := os.LookupEnv("HOME")
    if !ok {
	return "", fmt.Errorf("no home")
    }
    return val, nil
}
