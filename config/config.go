package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type ServerConfig struct {
	ControlAddr string
	PublicAddr  string
	DataAddr    string
	Token       string
}

type ClientConfig struct {
	Name        string
	ControlAddr string
	DataAddr    string
	TargetAddr  string
	Token       string
}

func LoadServer(path string) (ServerConfig, error) {
	values, err := loadMap(path)
	if err != nil {
		return ServerConfig{}, err
	}
	cfg := ServerConfig{
		ControlAddr: values["control_addr"],
		PublicAddr:  values["public_addr"],
		DataAddr:    values["data_addr"],
		Token:       values["token"],
	}
	if cfg.ControlAddr == "" || cfg.PublicAddr == "" || cfg.DataAddr == "" {
		return ServerConfig{}, fmt.Errorf("control_addr, public_addr, and data_addr are required")
	}
	return cfg, nil
}

func LoadClient(path string) (ClientConfig, error) {
	values, err := loadMap(path)
	if err != nil {
		return ClientConfig{}, err
	}
	cfg := ClientConfig{
		Name:        values["name"],
		ControlAddr: values["control_addr"],
		DataAddr:    values["data_addr"],
		TargetAddr:  values["target_addr"],
		Token:       values["token"],
	}
	if cfg.Name == "" || cfg.ControlAddr == "" || cfg.DataAddr == "" || cfg.TargetAddr == "" {
		return ClientConfig{}, fmt.Errorf("name, control_addr, data_addr, and target_addr are required")
	}
	return cfg, nil
}

func loadMap(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid config line: %q", line)
		}
		key := strings.TrimSpace(parts[0])
		value := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}
