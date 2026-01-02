//go:build windows
package main

import (
    "fmt"
    "os"
)

func homedir() (string, error) {
    val, ok := os.LookupEnv("USERPROFILE")
    if !ok {
	//panic(fmt.Errorf("no home"))
	return "", fmt.Errorf("no home")
    }
    return val, nil
}
