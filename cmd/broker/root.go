package main

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	viper.AutomaticEnv()
	viper.SetEnvPrefix("SPIFFE_IAM_BROKER")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	rootCmd.PersistentFlags().String("addr", "127.0.0.1:9876", "listen address")
	rootCmd.PersistentFlags().String("agent-socket", "/run/secrets/workload-spiffe-uds/socket", "Spire-Agent socket")
	rootCmd.PersistentFlags().String("audience", "", "JWT audience")
	viper.BindPFlag("addr", rootCmd.PersistentFlags().Lookup("addr"))
}

var rootCmd = &cobra.Command{
	Use:   "broker",
	Short: "start SPIFFE IAM Broker",
}
