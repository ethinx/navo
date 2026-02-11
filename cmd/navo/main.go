package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ethinx/navo/internal/config"
	"github.com/ethinx/navo/internal/expand"
	"github.com/ethinx/navo/internal/store"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "navo",
		Usage: "role database for batch machine management",
		Commands: []*cli.Command{
			configCommand(),
			namespaceCommand(),
			roleCommand(),
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func configCommand() *cli.Command {
	return &cli.Command{
		Name:      "config",
		Usage:     "get or set config values",
		ArgsUsage: "[key] [key=value ...]",
		Action: func(c *cli.Context) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			args := c.Args()
			if args.Len() == 0 {
				return printConfig(cfg)
			}

			if args.Len() == 1 && !strings.Contains(args.First(), "=") {
				value, err := config.Get(cfg, args.First())
				if err != nil {
					return err
				}
				if value != "" {
					fmt.Fprintln(os.Stdout, value)
				}
				return nil
			}

			for i := 0; i < args.Len(); i++ {
				arg := args.Get(i)
				if !strings.Contains(arg, "=") {
					return fmt.Errorf("invalid config argument: %s", arg)
				}
				parts := strings.SplitN(arg, "=", 2)
				if err := config.Set(cfg, parts[0], parts[1]); err != nil {
					return err
				}
			}

			return config.Save(cfg)
		},
	}
}

func namespaceCommand() *cli.Command {
	return &cli.Command{
		Name:  "namespace",
		Usage: "manage namespaces",
		Subcommands: []*cli.Command{
			namespaceCreateCommand(),
			namespaceListCommand(),
		},
		Action: func(c *cli.Context) error {
			return cli.ShowSubcommandHelp(c)
		},
	}
}

func namespaceCreateCommand() *cli.Command {
	return &cli.Command{
		Name:      "create",
		Usage:     "create a namespace",
		ArgsUsage: "<namespace>",
		Action: func(c *cli.Context) error {
			if c.Args().Len() != 1 {
				return errors.New("usage: navo namespace create <namespace>")
			}
			root, err := dataRoot()
			if err != nil {
				return err
			}
			s := store.New(root)
			return s.EnsureNamespace(c.Args().First())
		},
	}
}

func namespaceListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "list namespaces",
		Action: func(c *cli.Context) error {
			root, err := dataRoot()
			if err != nil {
				return err
			}
			namespaces, err := store.New(root).ListNamespaces()
			if err != nil {
				return err
			}
			for _, ns := range namespaces {
				fmt.Fprintln(os.Stdout, ns)
			}
			return nil
		},
	}
}

func roleCommand() *cli.Command {
	return &cli.Command{
		Name:      "role",
		Usage:     "manage roles and expand items",
		ArgsUsage: "<role> <add|del> <item>",
		UsageText: "navo role <role> <add|del> <item>\n   navo role set <role> --from-file <path>\n   navo role get @<role>",
		Subcommands: []*cli.Command{
			roleSetCommand(),
			roleGetCommand(),
		},
		Action: func(c *cli.Context) error {
			if c.Args().Len() == 0 {
				return cli.ShowSubcommandHelp(c)
			}
			if c.Args().Len() != 3 {
				return errors.New("usage: navo role <role> <add|del> <item>")
			}
			role := c.Args().Get(0)
			action := c.Args().Get(1)
			item := c.Args().Get(2)

			root, err := dataRoot()
			if err != nil {
				return err
			}
			s := store.New(root)

			switch action {
			case "add":
				return s.AddRoleItem(role, item)
			case "del":
				_, err := s.DeleteRoleItem(role, item)
				return err
			default:
				return fmt.Errorf("unknown role action: %s", action)
			}
		},
	}
}

func roleSetCommand() *cli.Command {
	return &cli.Command{
		Name:      "set",
		Usage:     "set role content from a file",
		ArgsUsage: "<role>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "from-file",
				Aliases:  []string{"f"},
				Required: true,
				Usage:    "path to the source file",
			},
		},
		Action: func(c *cli.Context) error {
			if c.Args().Len() != 1 {
				return errors.New("usage: navo role set <role> --from-file <path>")
			}
			root, err := dataRoot()
			if err != nil {
				return err
			}
			role := c.Args().First()
			src := c.String("from-file")
			return store.New(root).WriteRoleFromFile(role, src)
		},
	}
}

func roleGetCommand() *cli.Command {
	return &cli.Command{
		Name:      "get",
		Usage:     "expand a role",
		ArgsUsage: "@<role>",
		Action: func(c *cli.Context) error {
			if c.Args().Len() != 1 {
				return errors.New("usage: navo role get @<role>")
			}
			role := strings.TrimPrefix(c.Args().First(), "@")
			if role == "" {
				return fmt.Errorf("role is empty")
			}
			root, err := dataRoot()
			if err != nil {
				return err
			}
			expander := expand.New(store.New(root))
			items, err := expander.Expand(role)
			if err != nil {
				return err
			}
			for _, item := range items {
				fmt.Fprintln(os.Stdout, item)
			}
			return nil
		},
	}
}

func printConfig(cfg config.Config) error {
	keys := make([]string, 0, len(cfg))
	for k := range cfg {
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(os.Stdout, "%s=%s\n", k, cfg[k])
	}
	return nil
}

func dataRoot() (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	return config.DataDir(cfg)
}
