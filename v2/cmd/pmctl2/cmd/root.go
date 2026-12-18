package cmd

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/cybozu-go/log"
	"github.com/spf13/cobra"
)

var globalParams struct {
	endpoint string
}

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pmctl2",
	Short: "control nodes, pods, and networks on placemat",
	Long:  `pmctl is a command-line tool to control nodes, pods, and networks on placemat`,
	// Errors are logged by Execute.
	SilenceErrors: true,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Show usage only for errors in arguments and flags.
		cmd.SilenceUsage = true
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := rootCmd.ExecuteContext(ctx)
	stop()
	if err != nil {
		log.ErrorExit(err)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&globalParams.endpoint, "endpoint", "http://localhost:10808", "API endpoint of the target placemat")
}
