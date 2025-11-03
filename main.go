package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hxadogar/tunnelkit/client"
	"github.com/hxadogar/tunnelkit/config"
	"github.com/hxadogar/tunnelkit/server"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "server":
		err = runServer(os.Args[2:])
	case "client":
		err = runClient(os.Args[2:])
	default:
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runServer(args []string) error {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to server config")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *configPath == "" {
		return fmt.Errorf("--config is required")
	}
	cfg, err := config.LoadServer(*configPath)
	if err != nil {
		return err
	}
	return server.Run(cfg)
}

func runClient(args []string) error {
	fs := flag.NewFlagSet("client", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to client config")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *configPath == "" {
		return fmt.Errorf("--config is required")
	}
	cfg, err := config.LoadClient(*configPath)
	if err != nil {
		return err
	}
	return client.Run(cfg)
}

func usage() {
	fmt.Println("tunnelkit <server|client> --config <path>")
}
