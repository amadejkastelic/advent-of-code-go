package aoc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	tokenEnvVar    = "AOC_SESSION"
	tokenCacheDir  = "advent-of-code-go"
	tokenCacheFile = "session"
)

func resolveToken() (string, error) {
	if token := strings.TrimSpace(os.Getenv(tokenEnvVar)); token != "" {
		return token, nil
	}

	if token, err := readCachedToken(); err == nil && token != "" {
		return token, nil
	}

	fmt.Print("Input token: ")
	var token string
	if _, err := fmt.Scan(&token); err != nil {
		return "", err
	}
	token = strings.TrimSpace(token)

	if err := writeCachedToken(token); err != nil {
		fmt.Printf("failed to cache token: %v\n", err)
	}

	return token, nil
}

func tokenCachePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, tokenCacheDir, tokenCacheFile), nil
}

func readCachedToken() (string, error) {
	path, err := tokenCachePath()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func writeCachedToken(token string) error {
	path, err := tokenCachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(token), 0o600)
}

func clearCachedToken() error {
	path, err := tokenCachePath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
