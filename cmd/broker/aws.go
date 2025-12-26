package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Dimss/spiffe-iam-broker/pkg/provider"
	"github.com/Dimss/spiffe-iam-broker/pkg/srv"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
	"go.uber.org/zap"
)

func init() {
	awsBrokerCmd.PersistentFlags().String("region", "eu-north-1", "AWS Region")
	awsBrokerCmd.PersistentFlags().String("role-arn", "", "AWS Role ARN")
	viper.BindPFlag("region", awsBrokerCmd.PersistentFlags().Lookup("region"))
	viper.BindPFlag("role-arn", awsBrokerCmd.PersistentFlags().Lookup("role-arn"))
	rootCmd.AddCommand(awsBrokerCmd)
}

var awsBrokerCmd = &cobra.Command{
	Use:   "aws",
	Short: "start aws iam broker instance",
	Run: func(cmd *cobra.Command, args []string) {
		logger, _ := zap.NewDevelopment()
		clientOptions := workloadapi.WithClientOptions(workloadapi.WithAddr(viper.GetString("agent-socket")))
		jwtSource, err := workloadapi.NewJWTSource(context.Background(), clientOptions)
		if err != nil {
			logger.Fatal("Unable to create JWTSource", zap.Error(err))
		}
		defer jwtSource.Close()
		// run the http server
		srv.NewServer(
			viper.GetString("addr"),
			provider.NewAwsProvider(
				jwtSource,
				viper.GetString("audience"),
				viper.GetString("role-arn"),
				viper.GetString("region"),
				logger),
			logger,
		).Run()
		// watch for os signals
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		for {
			select {
			case s := <-sigCh:
				logger.Info("shutting down", zap.String("signal", s.String()))
				zap.S().Info("bye bye 👋")
				os.Exit(0)
			}
		}
	},
}
