package clientrepair

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CommandName is the backend subcommand: opentoggl repair-client-projects [--apply].
const CommandName = "repair-client-projects"

// RunCommand prints the plan, and only changes data when --apply is given.
func RunCommand(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	flags := flag.NewFlagSet(CommandName, flag.ContinueOnError)
	flags.SetOutput(stdout)
	apply := flags.Bool("apply", false, "move the entries; without it nothing changes (dry run)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	dsn := strings.TrimSpace(getenv("DATABASE_URL"))
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	if !*apply {
		resolutions, plan, err := Preview(ctx, pool)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(stdout, "Dry run: nothing is changed. Run again with --apply to move these entries."); err != nil {
			return err
		}
		return WriteReport(stdout, resolutions, plan)
	}
	resolutions, plan, err := Apply(ctx, pool)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout, "Applied:"); err != nil {
		return err
	}
	return WriteReport(stdout, resolutions, plan)
}
