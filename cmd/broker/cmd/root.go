package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	RootCmd.PersistentFlags().String("addr", "127.0.0.1:9876", "listen address")
	RootCmd.PersistentFlags().String("provider", "aws", "specify provider")
	viper.BindPFlag("addr", RootCmd.PersistentFlags().Lookup("addr"))

}

var RootCmd = &cobra.Command{
	Use:   "broker",
	Short: "start spiffe-iam-broker",
}
