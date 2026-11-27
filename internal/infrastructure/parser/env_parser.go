package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type EnvVar struct {
	Key   string
	Value string

	DefaultValue string
	Description  string
}

type EnvConfig struct {
	Variables map[string]*EnvVar
	Order     []string
}

func ParseEnvExample(filePath string) (*EnvConfig, error) {
	file, err := os.Open(filePath)

	if err != nil {
		return nil, fmt.Errorf("Can't read the \".env.example\" file. %W", err)
	}

	defer file.Close()

	config := &EnvConfig{
		Variables: make(map[string]*EnvVar),
		Order:     []string{},
	}

	scanner := bufio.NewScanner(file)
	var lastComment string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue // Ignore empty lines
		}

		// Comentaries for description
		if strings.HasPrefix(line, "#") {
			lastComment = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			continue // Line don't need be splitted
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue // Key, Value only
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		value = strings.Trim(value, `"'`) // Cut quotation marks

		envVar := &EnvVar{
			Key:          key,
			Value:        value,
			DefaultValue: value,
			Description:  lastComment,
		}

		config.Variables[key] = envVar
		config.Order = append(config.Order, key)

		lastComment = "" // Clear the last comment
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("Error reading the \".env.example\" file: %w", err)
	}

	return config, nil
}
