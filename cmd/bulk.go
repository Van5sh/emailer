package cmd

import (
	"fmt"

	"github.com/Van5sh/emailer/internal/config"
	csvreader "github.com/Van5sh/emailer/internal/csv"
	"github.com/Van5sh/emailer/internal/email"
	"github.com/spf13/cobra"
)

var (
	bulkFile     string
	bulkTemplate string
)

var bulkCmd = &cobra.Command{
	Use:   "bulk",
	Short: "Send emails from a CSV file",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		emails, err := csvreader.ReadEmails(bulkFile, bulkTemplate)
		if err != nil {
			return err
		}

		validator := email.NewValidator()
		sender := email.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SenderEmail)
		service := email.NewEmailService(validator, sender)

		successCount := 0
		failureCount := 0

		for index, message := range emails {
			if err := service.SendEmail(message); err != nil {
				failureCount++
				fmt.Printf("[%d] Failed for %s: %v\n", index+1, message.To, err)
				continue
			}

			successCount++
			fmt.Printf("[%d] Email sent successfully to %s\n", index+1, message.To)
		}

		fmt.Println("\nBulk send completed")
		fmt.Printf("Successful: %d\n", successCount)
		fmt.Printf("Failed: %d\n", failureCount)

		if failureCount > 0 {
			return fmt.Errorf("bulk send completed with %d failure(s)", failureCount)
		}

		return nil
	},
}

func init() {
	bulkCmd.Flags().StringVarP(&bulkFile, "file", "f", "", "CSV file path")
	bulkCmd.Flags().StringVar(&bulkTemplate, "template", "", "HTML template file path used for every CSV row")
	_ = bulkCmd.MarkFlagRequired("file")
	rootCmd.AddCommand(bulkCmd)
}
