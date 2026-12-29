// Package commands holds the Artisan-style console commands and the schedule.
package commands

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"

	"app/services"
)

var All = []laravel.Command{
	&PurgeTokens{},
}

// Schedule registers recurring work. Run it with `schedule:work`, or a per-minute cron entry for
// `schedule:run`.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("tokens:purge").Daily()
}

// PurgeTokens deletes access and refresh tokens that expired more than a day ago.
type PurgeTokens struct{}

func (*PurgeTokens) Name() string { return "tokens:purge" }
func (*PurgeTokens) Description() string {
	return "Delete access and refresh tokens that expired over a day ago"
}

func (*PurgeTokens) Run(ctx context.Context, c *console.Console) error {
	removed, err := services.From(ctx).Tokens.PurgeExpired(ctx)
	if err != nil {
		return err
	}

	c.Line(fmt.Sprintf("Removed %d expired tokens.", removed))

	return nil
}
