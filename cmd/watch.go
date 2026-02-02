package cmd

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Continuously check filters for new ads and log them",
	Run: func(cmd *cobra.Command, args []string) {
		logfile, _ := cmd.Flags().GetString("log-file")
		if logfile == "" {
			logfile = "new_ads.log"
		}

		f, err := os.OpenFile(logfile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
		defer f.Close()

		logger := log.New(f, "", 0)

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		log.Printf("Started watch loop, logging new ads to %s", logfile)

		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("Watch interrupted, exiting")
				return
			case <-ticker.C:
				filters, err := svc.ListFilters()
				if err != nil {
					log.Printf("Error listing filters: %v", err)
					continue
				}

				now := time.Now()
				for _, f := range filters {
					// If RefreshTime is zero or negative, skip
					if f.RefreshTime <= 0 {
						continue
					}

					// If never refreshed or due
					due := now.Sub(f.RefreshedAt) >= time.Duration(f.RefreshTime)*time.Minute || f.RefreshedAt.IsZero()
					if due {
						saved, err := svc.CheckFilterAndLog(&f, logger)
						if err != nil {
							log.Printf("Error checking filter %d: %v", f.ID, err)
							continue
						}
						if saved > 0 {
							log.Printf("Filter %d (%s): %d new ads found and logged", f.ID, f.Name, saved)
						}
					}
				}
			}
		}
	},
}

func init() {
	watchCmd.Flags().String("log-file", "new_ads.log", "Path to file where new ads will be logged")
	rootCmd.AddCommand(watchCmd)
}
