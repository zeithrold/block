package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
	"github.com/zeithrold/block/internal/logging"
)

func newEngine(cmd *cobra.Command, directory string) *engine.Engine {
	return engine.NewWithLogger(directory, logging.NewCLI(cmd.ErrOrStderr()))
}

func currentEngine(cmd *cobra.Command) (*engine.Engine, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("find current working directory: %w", err)
	}
	return newEngine(cmd, cwd), nil
}
