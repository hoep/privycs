package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// Sequencing host changes so a partial failure leaves nothing behind.
//
// A settings endpoint can change two or three host properties in one request. If
// the second one fails, the first has already happened. Without an undo the host
// ends up in a state nobody asked for and nothing recorded, which is worse than
// the original defect of a setting that did nothing.
//
// hostChangeSet applies changes in order, keeps each undo, and reverts everything
// it did if a later change fails. The database is written only after this
// succeeds, so a stored value never claims something the host refused.

// hostChangeSet accumulates applied changes and their undos.
type hostChangeSet struct {
	applied []appliedHostChange
}

// appliedHostChange pairs a description with its undo, for the log and the revert.
type appliedHostChange struct {
	what string
	undo hostUndo
}

// apply runs one change. A change that reports no undo was a no-op and is not
// recorded -- reverting it would be a change of its own.
func (h *hostChangeSet) apply(
	ctx context.Context,
	what string,
	do func(context.Context) (hostUndo, error),
) error {
	undo, err := do(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if undo != nil {
		h.applied = append(h.applied, appliedHostChange{what: what, undo: undo})
	}
	return nil
}

// revert undoes everything applied, most recent first, and reports what it could
// not undo. It never returns an error: the caller is already failing the request,
// and a revert that partly failed needs to be visible in the log, not folded into
// the message the operator sees for the original failure.
func (h *hostChangeSet) revert(ctx context.Context) {
	for i := len(h.applied) - 1; i >= 0; i-- {
		change := h.applied[i]
		if err := change.undo(ctx); err != nil {
			logger.Error("host: could not undo %q after a later change failed; "+
				"the host may need attention: %v", change.what, err)
			continue
		}
		logger.Info("host: undid %q after a later change failed", change.what)
	}
	h.applied = nil
}

// count reports how many changes actually touched the host, for the log.
func (h *hostChangeSet) count() int { return len(h.applied) }

// applySystemHostSettings applies the host-facing parts of the system section.
//
// The log level is not here: it is in-process, cannot fail, and is applied by the
// handler after the write (see log_level_runtime.go).
func applySystemHostSettings(ctx context.Context, s *SystemSettings) error {
	if s == nil {
		return nil
	}

	changes := &hostChangeSet{}
	if err := changes.apply(ctx, "timezone", func(c context.Context) (hostUndo, error) {
		return applyTimezone(c, s.Timezone)
	}); err != nil {
		changes.revert(ctx)
		return err
	}
	if err := changes.apply(ctx, "hostname", func(c context.Context) (hostUndo, error) {
		return applyHostname(c, s.Hostname)
	}); err != nil {
		changes.revert(ctx)
		return err
	}

	if n := changes.count(); n > 0 {
		logger.Info("host: applied %d system change(s)", n)
	}
	return nil
}

// applySecurityHostSettings applies the host-facing parts of the security section.
//
// FirewallEnabled is accepted and stored but not applied. There is no host
// firewall on this platform to switch: what is measured as "firewall enabled" is
// the product's own iptables chains, and flushing those would disable the VPN data
// path and every ban rather than opening a host firewall. See
// host_settings_apply.go. Storing a value that governs nothing is exactly what
// this work set out to remove, so the mismatch is reported rather than hidden.
func applySecurityHostSettings(ctx context.Context, s *SecuritySettings) error {
	if s == nil {
		return nil
	}

	changes := &hostChangeSet{}
	if err := changes.apply(ctx, "automatic updates", func(c context.Context) (hostUndo, error) {
		return applyAutoUpdates(c, s.AutoSecurityUpdates)
	}); err != nil {
		changes.revert(ctx)
		return err
	}
	if err := changes.apply(ctx, "key-only SSH", func(c context.Context) (hostUndo, error) {
		return applySSHKeyOnlyAuth(c, s.SSHKeyAuthentication)
	}); err != nil {
		changes.revert(ctx)
		return err
	}

	if n := changes.count(); n > 0 {
		logger.Info("host: applied %d security change(s)", n)
	}
	return nil
}

// hostSettingsError phrases a host failure for the operator.
//
// The underlying error names the command and its output, which is what makes a
// sudo or unit-file problem diagnosable. It is safe to return: these endpoints are
// admin-only, and withholding the reason would leave the operator guessing why
// their change was refused.
func hostSettingsError(err error) string {
	return "The host refused the change and nothing was saved: " +
		strings.TrimSpace(err.Error())
}
