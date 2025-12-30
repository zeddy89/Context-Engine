package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	debug   bool
	model   string
	version string = "dev"
)

var rootCmd = &cobra.Command{
	Use:   "ce",
	Short: "Context Engine - Autonomous project builder",
	Long: `Context Engine is an autonomous project builder that uses Claude Code
to implement features from a specification.

It manages the full development lifecycle:
  - Project initialization with harness setup
  - Feature extraction and planning
  - Autonomous implementation loops
  - Testing and verification
  - Memory and context management`,
}

func Execute() error {
	return rootCmd.Execute()
}

func SetVersion(v string) {
	version = v
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ~/.config/ce/config.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "enable debug output")
	rootCmd.PersistentFlags().StringVarP(&model, "model", "m", "sonnet", "model to use (sonnet/opus)")

	// Bind flags to viper
	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	viper.BindPFlag("model", rootCmd.PersistentFlags().Lookup("model"))

	// Add subcommands
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(loopCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(scaffoldCmd)
	rootCmd.AddCommand(mcpCmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("$HOME/.config/ce")
		viper.AddConfigPath(".")
	}

	// Environment variables
	viper.SetEnvPrefix("CE")
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("model", "sonnet")
	viper.SetDefault("max_sessions", 100)
	viper.SetDefault("session_timeout", 3600)

	// Read config (ignore if not found)
	viper.ReadInConfig()
}

// Version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(cmd.OutOrStdout(), "Context Engine %s\n", version)
	},
}
