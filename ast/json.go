package ast

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// WriteJSON marshals the module to indented JSON and writes it to a file.
// Creates parent directories if needed.
func (m *Module) WriteJSON(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ToJSON marshals the module to a JSON string.
func (m *Module) ToJSON() (string, error) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ReadJSON reads a JSON file and unmarshals it into a Module.
func ReadJSON(path string) (*Module, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ReadJSONString(string(data))
}

// ReadJSONString unmarshals a JSON string into a Module.
func ReadJSONString(input string) (*Module, error) {
	var m Module
	if err := json.Unmarshal([]byte(input), &m); err != nil {
		return nil, err
	}
	return &m, nil
}
