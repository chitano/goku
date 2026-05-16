package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func convertFile(inputPath, outputPath string) error {
	inputFormat, err := fileFormat(inputPath)
	if err != nil {
		return err
	}

	outputFormat, err := fileFormat(outputPath)
	if err != nil {
		return err
	}

	if inputFormat == outputFormat {
		return fmt.Errorf("Requested output must in different format then input file")
	}

	inputData, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	var value any
	switch inputFormat {
	case "json":
		if err := json.Unmarshal(inputData, &value); err != nil {
			return fmt.Errorf("invalid JSON input: %w", err)
		}
	case "yaml":
		if err := yaml.Unmarshal(inputData, &value); err != nil {
			return fmt.Errorf("invalid YAML input: %w", err)
		}
		value = normalizeYAMLValue(value)
	}

	var outputData []byte
	switch outputFormat {
	case "json":
		outputData, err = json.MarshalIndent(value, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to encode JSON output: %w", err)
		}
		outputData = append(outputData, '\n')
	case "yaml":
		outputData, err = yaml.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to encode YAML output: %w", err)
		}
	}

	if err := os.WriteFile(outputPath, outputData, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

func fileFormat(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		return "json", nil
	case ".yaml", ".yml":
		return "yaml", nil
	default:
		return "", fmt.Errorf("unsupported file extension %q; use .json, .yaml, or .yml", ext)
	}
}

func normalizeYAMLValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		normalized := make(map[string]any, len(typed))
		for key, val := range typed {
			normalized[key] = normalizeYAMLValue(val)
		}
		return normalized
	case map[any]any:
		normalized := make(map[string]any, len(typed))
		for key, val := range typed {
			normalized[fmt.Sprint(key)] = normalizeYAMLValue(val)
		}
		return normalized
	case []any:
		for i, val := range typed {
			typed[i] = normalizeYAMLValue(val)
		}
		return typed
	default:
		return value
	}
}
