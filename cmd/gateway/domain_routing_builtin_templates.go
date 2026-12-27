package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

func ensureBuiltinDomainTemplates(db *sql.DB) {
	n, err := repository.NewDomainRoutingRepository(db).EnsureBuiltinTemplates(context.Background())
	if err != nil {
		logger.Warning("Service templates for domain routing could not be created: %v", err)
	} else if n > 0 {
		logger.Info("Created %d service templates for domain routing", n)
	}
}
