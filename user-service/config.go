package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

/* Environment Utility */

func loadEnvStr(key string, result *string) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	*result = s
}

func loadEnvInt(key string, result *int) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return
	}

	*result = n
}

func loadEnvUint64(key string, result *uint64) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	n, err := strconv.Atoi(s)
	if err != nil {
		return
	}

	*result = uint64(n)
}

func loadEnvBool(key string, result *bool) {
	s, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	n, err := strconv.ParseBool(s)
	if err != nil {
		return
	}

	*result = n
}

/* Configuration */

type Config struct {
	AppHostname    string
	PGHosts        string
	PGUsername     string
	PGPassword     string
	PGDBName       string
	PGSSLMode      string
	PGConnIdle     int
	PGConnMax      int
	PGConnLifetime int
	PGPort         int
	AppPort        int
}

func (c Config) DBPathIndex() string {
	return fmt.Sprintf("host=%s dbname=%s user=%s password=%s port=%d sslmode=%s", c.PGHosts, c.PGDBName, c.PGUsername, c.PGPassword, c.PGPort, c.PGSSLMode)
}

func (c *Config) loadFromEnv() {
	loadEnvStr("POSTGRES_HOST", &c.PGHosts)
	loadEnvInt("POSTGRES_PORT", &c.PGPort)
	loadEnvStr("POSTGRES_USER", &c.PGUsername)
	loadEnvStr("POSTGRES_PASSWORD", &c.PGPassword)
	loadEnvStr("POSTGRES_DBNAME", &c.PGDBName)
	loadEnvStr("POSTGRES_SSL_MODE", &c.PGSSLMode)
	loadEnvInt("POSTGRES_CONN_IDLE", &c.PGConnIdle)
	loadEnvInt("POSTGRES_CONN_MAX", &c.PGConnMax)
	loadEnvInt("POSTGRES_CONN_LIFETIME", &c.PGConnLifetime)
	loadEnvInt("APP_PORT", &c.AppPort)
	loadEnvStr("APP_HOSTNAME", &c.AppHostname)
}

func defaultConfig() Config {
	return Config{}
}

func loadFromFile(c *Config) {
	root, _ := os.Getwd()
	projectDirName := filepath.Base(root)
	var filePath string
	projectName := regexp.MustCompile(`^(.*` + projectDirName + `)`)
	currentWorkDirectory, _ := os.Getwd()
	rootPath := projectName.Find([]byte(currentWorkDirectory))
	switch runtime.GOOS {
	case "windows":
		filePath = fmt.Sprintf(string(rootPath) + `/.env`)
	case "linux":
		filePath = fmt.Sprintf(string(rootPath) + `/.env`)
	}

	/*
	 * Check if there is an .env file available on the current directory
	 * and load it.
	 */
	f, _ := os.Open(filePath)
	defer f.Close()

	/*
	 * Read line by line from the file, and store it
	 * in the environment variable.
	 */
	var scanner = bufio.NewScanner(f)
	for scanner.Scan() {
		var line = scanner.Text()

		/* Skip comments and empty lines */
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}

		var key = line[:strings.Index(line, "=")]
		var value = line[strings.Index(line, "=")+1:]
		if value[0] == '"' {
			value = value[1 : len(value)-1]
		}

		/* Should skip Setenv if key already exists */
		if _, ok := os.LookupEnv(key); ok {
			continue
		}

		/* set on os */
		os.Setenv(key, value)
	}
	c.loadFromEnv()
}

/*
 * How to load the configuration, the highest priority loaded last
 * First: Initialise to default config
 * Second: Replace with environment variables
 * Third: Replace with configuration file
 */
func loadConfig() Config {
	cfg := defaultConfig()
	cfg.loadFromEnv()
	loadFromFile(&cfg)

	return cfg
}
