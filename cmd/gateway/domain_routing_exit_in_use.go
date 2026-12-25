package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// errExitInUse says which domain routing rules keep an exit from being deleted.
// A rule stores the number of its exit. Without the exit its traffic is blocked,
// also when an exit of the same name is created afterwards: that has a new number.
type errExitInUse struct{ rules []string }

func (e *errExitInUse) Error() string {
	return fmt.Sprintf("still used by domain routing (%s)", strings.Join(e.rules, ", "))
}

// exitsInUse returns an *errExitInUse if domain routing uses one of the exits
// that would be deleted. scope says what id stands for.
func exitsInUse(ctx context.Context, db *sql.DB, scope repository.ExitScope, id int) error {
	rules, err := repository.NewDomainRoutingRepository(db).GroupNamesUsingExits(ctx, scope, id)
	if err != nil {
		return err
	}
	if len(rules) > 0 {
		return &errExitInUse{rules: rules}
	}
	return nil
}

// deleteBlockedByDomainRouting answers the request if exits that would be
// deleted are still in use. what names the thing to be deleted.
func (g *Gateway) deleteBlockedByDomainRouting(w http.ResponseWriter, r *http.Request, scope repository.ExitScope, id int, what string) bool {
	err := exitsInUse(r.Context(), g.dbManager.GetDB(), scope, id)
	if err == nil {
		return false
	}
	var inUse *errExitInUse
	if errors.As(err, &inUse) {
		respondWithError(w, http.StatusConflict, fmt.Sprintf("%s is still used by domain routing (%s). Choose another exit for these rules or delete them first",
			what, strings.Join(inUse.rules, ", ")), nil)
		return true
	}
	logger.Error("%s %d not deleted: %v", what, id, err)
	respondWithError(w, http.StatusInternalServerError, "Failed to check the domain routing rules", nil)
	return true
}
