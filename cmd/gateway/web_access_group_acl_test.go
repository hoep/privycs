package main

import (
	"context"
	"errors"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

func groupACLHandler(member bool, err error, seen *[]string) *WebAccessProxyHandler {
	return &WebAccessProxyHandler{groupMember: func(_ context.Context, userID string, ids []string) (bool, error) {
		*seen = append(*seen, userID)
		return member, err
	}}
}

// A member of an allowed group gets in; before, every group ACL denied all
// non-admins because groups were never looked up.
func TestIsUserAllowed_GroupMember(t *testing.T) {
	var seen []string
	h := groupACLHandler(true, nil, &seen)
	res := &repository.WebAccessResource{AllowedGroupIDs: []string{"6f1c1b2e-0000-4000-8000-000000000001"}}
	if !h.isUserAllowed(&JWTClaims{UserID: "anna_berger", Role: "user"}, res) {
		t.Fatal("group member was denied")
	}
	if len(seen) != 1 || seen[0] != "anna_berger" {
		t.Fatalf("lookup calls = %v", seen)
	}
}

func TestIsUserAllowed_NotInGroupOrLookupError(t *testing.T) {
	res := &repository.WebAccessResource{AllowedGroupIDs: []string{"g-1"}}
	var seen []string
	if groupACLHandler(false, nil, &seen).isUserAllowed(&JWTClaims{UserID: "u", Role: "user"}, res) {
		t.Fatal("non-member was let in")
	}
	if groupACLHandler(true, errors.New("db down"), &seen).isUserAllowed(&JWTClaims{UserID: "u", Role: "user"}, res) {
		t.Fatal("lookup error must deny (fail closed)")
	}
}

// Users listed by ID still get in without a group lookup; admins always do.
func TestIsUserAllowed_UserListAndAdminSkipGroupLookup(t *testing.T) {
	var seen []string
	h := groupACLHandler(false, nil, &seen)
	res := &repository.WebAccessResource{AllowedUserIDs: []string{"u-1"}, AllowedGroupIDs: []string{"g-1"}}
	if !h.isUserAllowed(&JWTClaims{UserID: "u-1", Role: "user"}, res) {
		t.Fatal("listed user denied")
	}
	if !h.isUserAllowed(&JWTClaims{UserID: "x", Role: "admin"}, res) {
		t.Fatal("admin denied")
	}
	if len(seen) != 0 {
		t.Fatalf("unexpected group lookups: %v", seen)
	}
}
