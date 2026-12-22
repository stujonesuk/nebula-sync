package cmd

import (
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/lovelaze/nebula-sync/internal/health"
)

var healthCmd = &cobra.Command{
	Use: "healthcheck",
	Run: func(cmd *cobra.Command, args []string) {
		port, err := health.Port()
		if err == nil {
			err = health.Check(health.URL(port))
		}
		if err != nil {
			log.Error().Err(err).Msg("Healthcheck failed")
			os.Exit(1)
		}
	},
}

func init() {
	healthCmd.Hidden = true
	rootCmd.AddCommand(healthCmd)
}
