package main

import (
	"strings"

	"github.com/zeiss/agents"
	"github.com/zeiss/agents/tools"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/spf13/cobra"
	"github.com/zeiss/prompts"
)

type Config struct {
	NatsURL string
	Owner   string
	Name    string
}

var cfg Config

func init() {
	RootCmd.PersistentFlags().StringVar(&cfg.NatsURL, "nats-url", cfg.NatsURL, "NATS URL")
	RootCmd.PersistentFlags().StringVarP(&cfg.Owner, "owner", "o", cfg.Owner, "owner")
	RootCmd.PersistentFlags().StringVarP(&cfg.Name, "name", "n", cfg.Name, "name")

	RootCmd.SilenceErrors = true
	RootCmd.SilenceUsage = true
}

var RootCmd = &cobra.Command{
	Use:   "builder",
	Short: "builder",
	RunE:  runE,
}

func runE(cmd *cobra.Command, args []string) error {
	nc, err := nats.Connect(cfg.NatsURL)
	if err != nil {
		return err
	}
	defer nc.Drain() // nolint:errcheck

	id := uuid.New().String()

	registry := tools.NewRegistry()
	agent := agents.New(cfg.Name, cfg.Owner, id, agents.WithTools(registry))

	inputs := prompts.Input{
		Role: prompts.RoleUser,
		Content: []prompts.MessageContent{
			{
				Content: prompts.MessageContentText{
					Text: strings.Join(args, ""),
				},
			},
		},
	}

	_, err = agent.Run(cmd.Context(), inputs)
	if err != nil {
		return err
	}

	return nil
}
