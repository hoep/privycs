package main

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Site-to-site links name each end after its direction, so both ends of a
// link have different names (interface names are unique across all sites):
// link "HQ-to-Branch" -> wg_HQ_to_Branch on site A, wg_Branch_to_HQ on site B.
// A link name without a direction keeps its name on site A; site B gets the
// same name with "_b". Ends are found by the interface ids stored on the link,
// never by name; the derived name is only the fallback for a link whose
// deploy failed before the ids were written.

var s2sDirectionPattern = regexp.MustCompile(`(?i)^\s*(.+?)\s*[-_ ]+to[-_ ]+\s*(.+?)\s*$`)

// s2sEndBaseName returns the name derived for one end ("a" or "b") of a link.
func s2sEndBaseName(linkName, side string) string {
	if m := s2sDirectionPattern.FindStringSubmatch(linkName); m != nil {
		if side == "b" {
			return sanitizeInterfaceName(m[2] + "_to_" + m[1])
		}
		return sanitizeInterfaceName(m[1] + "_to_" + m[2])
	}
	a := sanitizeInterfaceName(linkName)
	if side != "b" {
		return a
	}
	core := strings.TrimPrefix(a, "wg_")
	if len(core) > 10 {
		core = core[:10]
	}
	return "wg_" + core + "_b"
}

// s2sNewEndNames returns unique names for both ends of a new link. A name
// that is already in use gets the first free numbered variant (max 15
// characters, the Linux limit).
func s2sNewEndNames(ctx context.Context, db *sql.DB, linkName string) (string, string) {
	a := s2sUniqueVariant(ctx, db, s2sEndBaseName(linkName, "a"), "")
	b := s2sUniqueVariant(ctx, db, s2sEndBaseName(linkName, "b"), a)
	return a, b
}

func s2sUniqueVariant(ctx context.Context, db *sql.DB, base, also string) string {
	free := func(n string) bool {
		return !strings.EqualFold(n, also) && (db == nil || !interfaceNameTakenGlobally(ctx, db, n))
	}
	if free(base) {
		return base
	}
	stem := base
	if len(stem) > 13 {
		stem = stem[:13]
	}
	for i := 2; i <= 99; i++ {
		candidate := fmt.Sprintf("%s%d", stem, i)
		if len(candidate) > 15 {
			candidate = candidate[:15]
		}
		if free(candidate) {
			return candidate
		}
	}
	return base
}

// s2sEndName returns the name of one deployed end: read by its interface id,
// else the name derived from the link.
func s2sEndName(ctx context.Context, db *sql.DB, ifaceID sql.NullInt64, linkName, side string) string {
	if ifaceID.Valid && db != nil {
		if name, err := repository.NewSiteToSiteSQL(db).GetInterfaceNameByID(ctx, int(ifaceID.Int64)); err == nil && name != "" {
			return name
		}
	}
	return s2sEndBaseName(linkName, side)
}

// uniqueStrings returns its arguments without duplicates, in order.
func uniqueStrings(values ...string) []string {
	var out []string
	for _, v := range values {
		dup := false
		for _, o := range out {
			if o == v {
				dup = true
				break
			}
		}
		if !dup && v != "" {
			out = append(out, v)
		}
	}
	return out
}
