package setup

import (
	"context"
	_ "embed"

	"github.com/zitadel/zitadel/internal/database"
	"github.com/zitadel/zitadel/internal/eventstore"
)

var (
	//go:embed 66.sql
	addAllowedScopePrefixes string
)

type Apps7APIConfigsAddAllowedScopePrefixes struct {
	dbClient *database.DB
}

func (mig *Apps7APIConfigsAddAllowedScopePrefixes) Execute(ctx context.Context, _ eventstore.Event) error {
	_, err := mig.dbClient.ExecContext(ctx, addAllowedScopePrefixes)
	return err
}

func (mig *Apps7APIConfigsAddAllowedScopePrefixes) String() string {
	return "66_apps7_api_configs_add_allowed_scope_prefixes"
}
