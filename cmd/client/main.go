package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"dns-control/internal/client"
	"dns-control/internal/config"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg := config.NewClientConfig()

	flags := flag.NewFlagSet("dnsctl", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	flags.StringVar(&cfg.ServerURL, "server", cfg.ServerURL, "DNS server URL")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage:")
		fmt.Fprintln(flags.Output(), "  dnsctl [--server URL] list")
		fmt.Fprintln(flags.Output(), "  dnsctl [--server URL] add IP")
		fmt.Fprintln(flags.Output(), "  dnsctl [--server URL] remove IP")
		fmt.Fprintln(flags.Output())
		fmt.Fprintln(flags.Output(), "Options:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		return nil
	} else if err != nil {
		return err
	}

	commandArgs := flags.Args()
	if len(commandArgs) == 0 {
		flags.Usage()
		return nil
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}
	dnsClient := client.New(cfg.ServerURL, httpClient)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	switch commandArgs[0] {
	case "list":
		return runList(ctx, dnsClient, commandArgs[1:])
	case "add":
		return runAdd(ctx, dnsClient, commandArgs[1:])
	case "remove":
		return runRemove(ctx, dnsClient, commandArgs[1:])
	case "help", "--help", "-h":
		flags.Usage()
		return nil
	default:
		flags.Usage()
		return fmt.Errorf("unknown command %q", commandArgs[0])
	}
}

type dnsClient interface {
	List(ctx context.Context) ([]string, error)
	Add(ctx context.Context, server string) error
	Remove(ctx context.Context, server string) error
}

func runList(ctx context.Context, dnsClient dnsClient, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("list command does not accept arguments")
	}

	servers, err := dnsClient.List(ctx)
	if err != nil {
		return err
	}

	if len(servers) == 0 {
		fmt.Println("DNS servers are not configured")
		return nil
	}

	fmt.Println(strings.Join(servers, "\n"))
	return nil
}

func runAdd(ctx context.Context, dnsClient dnsClient, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: dnsctl add IP")
	}

	if err := dnsClient.Add(ctx, args[0]); err != nil {
		return err
	}

	fmt.Printf("DNS server added: %s\n", args[0])
	return nil
}

func runRemove(ctx context.Context, dnsClient dnsClient, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: dnsctl remove IP")
	}

	if err := dnsClient.Remove(ctx, args[0]); err != nil {
		return err
	}

	fmt.Printf("DNS server removed: %s\n", args[0])
	return nil
}
