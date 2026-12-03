package tungsten

import (
	"context"
	"errors"

	"go.laravel.com/console"
)

// InstallCommand is `laravel tungsten:install`.
type InstallCommand struct{}

func (InstallCommand) Name() string { return "tungsten:install" }
func (InstallCommand) Description() string {
	return "Install the Tungsten admin UI into the app's frontend"
}

func (InstallCommand) Run(ctx context.Context, c *console.Console) error {
	return errors.New("tungsten:install: not implemented yet")
}
