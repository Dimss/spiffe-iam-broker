package main

import (
	"github.com/Dimss/spiffe-iam-broker/cmd/broker/cmd"
	"log"
)

//func init() {
//	startCmd.PersistentFlags().String("addr", "127.0.0.1:9876", "listen address")
//	startCmd.PersistentFlags().String("provider", "aws", "specify provider")
//	startCmd.PersistentFlags().String("aws-role-arn", "", "AWS Role ARN")
//	startCmd.PersistentFlags().String("aws-region", "eu-north-1", "AWS Region")
//	viper.BindPFlag("addr", startCmd.PersistentFlags().Lookup("addr"))
//	viper.BindPFlag("aws-role-arn", startCmd.PersistentFlags().Lookup("aws-role-arn"))
//	viper.BindPFlag("aws-role-arn", startCmd.PersistentFlags().Lookup("aws-region"))
//}
//
//var startCmd = &cobra.Command{
//	Use:   "start",
//	Short: "start spiffe-aws-broker",
//	Run: func(cmd *cobra.Command, args []string) {
//		logger, _ := zap.NewDevelopment()
//		// run the http server
//		srv.NewServer(
//			viper.GetString("addr"),
//			provider.NewAwsProvider(logger),
//			logger,
//		).Run()
//		// watch for os signals
//		sigCh := make(chan os.Signal, 1)
//		signal.Notify(sigCh, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
//		for {
//			select {
//			case s := <-sigCh:
//				logger.Info("shutting down", zap.String("signal", s.String()))
//				zap.S().Info("bye bye 👋")
//				os.Exit(0)
//			}
//		}
//	},
//}

func main() {
	if err := cmd.RootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
