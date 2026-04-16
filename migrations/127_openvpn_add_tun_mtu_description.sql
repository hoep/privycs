-- Migration 127: Add tun_mtu and description columns to openvpn_interfaces
-- These fields exist in Go API types but were never migrated to the database.
-- tun_mtu: Configurable tunnel MTU (default 1420 for safe overhead handling)
-- description: Free-text description for the interface

ALTER TABLE openvpn_interfaces ADD COLUMN IF NOT EXISTS tun_mtu INTEGER DEFAULT 1420;
ALTER TABLE openvpn_interfaces ADD COLUMN IF NOT EXISTS description TEXT DEFAULT '';
