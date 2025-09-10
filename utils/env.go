package utils

import (
    "os"
    "strconv"
)

func Getenv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func Atoi(s string) int {
    v, err := strconv.Atoi(s)
    if err != nil {
        return 0
    }
    return v
}
