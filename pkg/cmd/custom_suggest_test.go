// Custom CLI extension code. Not generated.

package cmd

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestSuggestCommand(t *testing.T) {
	t.Parallel()

	alpha := &cli.Command{Name: "alpha"}
	beta := &cli.Command{Name: "beta", Commands: []*cli.Command{{Name: "gamma"}}}
	root := &cli.Command{
		Name:     "root",
		Commands: []*cli.Command{alpha, beta},
		Action:   func(context.Context, *cli.Command) error { return nil },
	}
	// Running the root wires up parent pointers so Lineage() is populated.
	require.NoError(t, root.Run(context.Background(), []string{"root"}))

	tests := []struct {
		name     string
		commands []*cli.Command
		provided string
		want     string
	}{
		{"unrelated input", root.Commands, "zzzzzz", ""},
		{"empty command slice", nil, "alpha", ""},
		{"close typo", []*cli.Command{{Name: "alpha"}}, "alpa", "Did you mean 'alpha'?"},
		{"nested subcommand", beta.Commands, "gama", "Did you mean 'root beta gamma'?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tt.want, suggestCommand(tt.commands, tt.provided))
		})
	}
}
