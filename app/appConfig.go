package app

import (
	"clonopher/api"
	"clonopher/app/config"
	"clonopher/app/core"
	"clonopher/internal"

	"clonopher/internal/loggy"
	"context"
	"path/filepath"
	"sync"

	"github.com/spf13/cobra"
)

var (
	loadedConfigByFlag  = false
	loadedDefaultConfig = false
	configPath          string
	roots               string
	src                 string
	info                string
	srcs                string
	infos               string
	Destination         string
	policy              = internal.PlcNotify
	env                 = "development"
	port                = 6520
	logLevel            string
	// runMode             = internal.CliMode
)

var rootCmd = &cobra.Command{
	Use:           "clonopher",
	Short:         "Organize files with Clonopher.",
	Long:          `Clonopher organizes files using configurable classifiers and destination policies.`,
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if configPath != "" {
			loadedConfigByFlag, err := config.Default.Setup(configPath)
			if !loadedConfigByFlag {
				if err != nil {
					return err
				}
				return loggy.Say("failed to load the flag-input config")
			}
		}

		if !loadedDefaultConfig && !loadedConfigByFlag {
			return loggy.Sayf("failed to Load a Config File, provide a default config here <%v> or use your own by -c or --config", filepath.Join(config.Default.App.AppConfigDir, internal.ConfigFileName))
		}

		flags := cmd.Flags()

		if flags.Changed("env") {
			config.Default.App.Env = env
		}
		err := ParseRoots(roots)
		if err != nil {
			return err
		}

		return nil
	},
}

func setRootFlags() {
	var flags = rootCmd.PersistentFlags()

	// General flags
	flags.StringVarP(
		&configPath, "config", "c", "",
		"Path to the configuration file.",
	)
	flags.StringVarP(
		&roots, "roots", "r", "",
		"Comma-Separated Root directory for file organization. e.g: Root1Name:Root1Path,Root2Name:Root2Path,...",
	)
	flags.StringVarP(
		&env, "env", "e", "development",
		"Application environment.",
	)
}

var apiCmd = &cobra.Command{
	Use:   "api",
	Short: "Start Clonopher API server",
	Args:  cobra.NoArgs,

	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("port") {
			config.Default.Api.Port = port
		}

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		apiConf := api.ApiConfig{
			Ctx:     ctx,
			Close:   cancel,
			Options: &config.Default,
		}

		internal.BannerConfig{
			Port: apiConf.Options.Api.Port,
		}.RenderBanner()

		return apiConf.Run()
	},
}

func setApiFlags() {
	// API flags
	flags := apiCmd.Flags()
	flags.IntVarP(
		&port, "port", "P", 6520,
		"Port used by the API server.",
	)
}

var cliCmd = &cobra.Command{
	Use:   "cli",
	Short: "Start Clonopher cli Organizer",
	Args:  cobra.NoArgs,

	RunE: func(cmd *cobra.Command, args []string) error {
		flags := cmd.Flags()
		if flags.Changed("policy") {
			config.Default.App.ActionPolicy = policy
		}
		if flags.Changed("loglevel") {
			config.Default.Cli.LogLevel = logLevel
		}

		var finalDstRoot string

		if Destination == "" {
			if config.Default.App.DefaultRoot == "" {
				return loggy.Say(`no destination root was selected, you have to set a root by adding flag -d or --destination <a valid root name in config file or a path
				 or the root you want your file to be processed in or set a root-name as default by adding 'default_root' to app/ section inside your config.`)
			} else {
				ok, err := internal.IsDir(config.Default.App.DefaultRoot)
				if ok {
					finalDstRoot = config.Default.App.DefaultRoot
				} else {
					if err != nil {
						return err
					}
					return loggy.Sayf("something went wrong while validating the destination Root: %v", config.Default.App.DefaultRoot)
				}
			}
		} else {
			var ok bool
			finalDstRoot, ok = config.Default.App.Roots[Destination]
			if !ok {
				finalDstRoot = Destination
			}
			ok, err := internal.IsDir(finalDstRoot)
			if !ok {
				if err != nil {
					return err
				}
				return loggy.Sayf("something went wrong while validating the destination Root: %v", finalDstRoot)
			}
		}

		var payloads []*core.Payload

		if config.Has(src) {
			payload, err := AssembleInput([]string{src}, info, finalDstRoot, config.Default.App.ActionPolicy)
			if err != nil {
				return err
			}
			payloads = append(payloads, payload)
		}

		if config.Has(srcs) {
			newPayloads, err := ParseSources(srcs, infos, finalDstRoot, config.Default.App.ActionPolicy)
			if err != nil {
				return err
			}
			payloads = append(payloads, newPayloads...)
		}

		done := make(chan struct{})
		tui, err := core.StartPayloadTUI(done, config.Default.Cli.LogLevel)
		if err != nil {
			return err
		}
		wg := sync.WaitGroup{}
		for _, p := range payloads {
			run := func() {
				_, err := p.Serve()
				if err != nil {
					loggy.AddNew(loggy.PdLError, err.Error())
				}
			}
			wg.Go(run)
		}

		wg.Wait()

		close(done)
		if err := tui.Wait(); err != nil {
			return err
		}

		return nil
	},
}

func setCliFlags() {
	flags := cliCmd.Flags()

	// Single-source mode
	flags.StringVarP(
		&src,
		"src",
		"s",
		"",
		"Single source file path.",
	)
	flags.StringVarP(
		&info,
		"info",
		"i",
		"",
		"Optional description for the source file. Use '-' to skip.",
	)

	// Multiple-source mode
	flags.StringVar(
		&srcs, "src-group", "",
		"Comma-separated source file paths. Use () for multiple files in a row, e.g: src1,(src2.1,src2.2),src3.",
	)
	flags.StringVar(
		&infos, "info-group", "",
		"Comma-separated descriptions corresponding to source paths. Use '-' to skip a description.",
	)

	flags.StringVarP(
		&Destination, "destination", "d", "",
		"Destination root: a root name or an absolute directory path.",
	)
	flags.StringVarP(
		&policy, "policy", "p", internal.PlcNotify,
		"Action policy: copy, move, notify, ask-copy, or ask-move.",
	)
	flags.StringVarP(
		&logLevel, "loglevel", "l", "",
		"Log level: error, warn, info, all.",
	)
}
