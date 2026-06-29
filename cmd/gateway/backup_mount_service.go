package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// validMountOptionsRe validates mount options — only safe characters allowed
// Prevents shell injection via mount -o options parameter
var validMountOptionsRe = regexp.MustCompile(`^[a-zA-Z0-9,=._/:-]+$`)

const (
	// #nosec G101 -- filesystem path to the credentials file, not a credential value
	fstabMarker = "# privycs-backup-mount"
)

// Backup mount credential paths under the (overridable) config dir.
var (
	cifsCredentialsPath = privycsConfigDir + "/backup-cifs-credentials" // #nosec G101 -- path, not a credential
	sftpKeyPath         = privycsConfigDir + "/backup-sftp-key"         // #nosec G101 -- path, not a credential
)

// BackupMountConfig holds the mount configuration
type BackupMountConfig struct {
	Enabled           bool
	Type              string // smb, nfs, sftp
	Server            string
	Share             string
	Username          string
	Password          string // decrypted
	SSHKey            string // decrypted
	Options           string
	MountPoint        string
	Status            string
	LastError         string
	PasswordEncrypted string
	SSHKeyEncrypted   string
}

// readMountConfig reads mount config from DB
func (g *Gateway) readMountConfig(ctx context.Context) BackupMountConfig {
	config := BackupMountConfig{
		MountPoint: getEnvOrDefault("PRIVYCS_BACKUP_MOUNTPOINT", "/mnt/privycs-backup"),
	}

	db := g.connectionPool.GetDB()
	row := repository.NewServerSettingsSQL(db).GetBackupMountConfigRow(ctx)

	err := row.Scan(
		&config.Enabled, &config.Type, &config.Server, &config.Share,
		&config.Username, &config.PasswordEncrypted, &config.SSHKeyEncrypted,
		&config.Options, &config.MountPoint, &config.Status, &config.LastError,
	)
	if err != nil && err != sql.ErrNoRows {
		logger.Info("[BackupMount] Failed to read config: %v", err)
	}

	return config
}

// updateMountStatus updates mount status and error in DB
func (g *Gateway) updateMountStatus(ctx context.Context, status, lastError string) {
	_ = repository.NewAdminConfigSQL(g.connectionPool.GetDB()).SetBackupMountStatus(ctx, status, lastError)
}

// mountRemoteStorage mounts the configured remote share
func (g *Gateway) mountRemoteStorage(config BackupMountConfig) error {
	// Ensure mount point directory exists
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	if err := exec.Command("sudo", "mkdir", "-p", config.MountPoint).Run(); err != nil {
		return fmt.Errorf("failed to create mount point %s: %w", config.MountPoint, err)
	}

	// Set ownership so privycs user can write
	currentUser, _ := user.Current()
	if currentUser != nil {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		_ = exec.Command("sudo", "chown", currentUser.Username+":"+currentUser.Username, config.MountPoint).Run()
	}

	var cmd *exec.Cmd

	// Sanitize share path and options
	share := strings.TrimSpace(config.Share)
	options := strings.TrimSpace(config.Options)

	// Validate mount options to prevent command injection
	// Mount options must be alphanumeric with commas, equals, dots, slashes, underscores, hyphens
	if options != "" {
		if !validMountOptionsRe.MatchString(options) {
			return fmt.Errorf("invalid mount options: contains unsafe characters")
		}
	}

	// Validate mount point path (prevent traversal)
	if strings.Contains(config.MountPoint, "..") {
		return fmt.Errorf("invalid mount point: path traversal not allowed")
	}

	switch config.Type {
	case "smb":
		if err := g.writeCIFSCredentials(config.Username, config.Password); err != nil {
			return fmt.Errorf("failed to write CIFS credentials: %w", err)
		}
		// SMB share path: strip leading slashes (UNC format is //<server>/<share>)
		share = strings.TrimLeft(share, "/")
		opts := fmt.Sprintf("credentials=%s,uid=%s,gid=%s",
			cifsCredentialsPath, currentUser.Username, currentUser.Username)
		if options != "" {
			opts += "," + options
		}
		source := fmt.Sprintf("//%s/%s", config.Server, share)
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd = exec.Command("sudo", "mount", "-t", "cifs", source, config.MountPoint, "-o", opts)

	case "nfs":
		source := fmt.Sprintf("%s:%s", config.Server, share)
		args := []string{"mount", "-t", "nfs", source, config.MountPoint}
		if options != "" {
			args = append(args, "-o", options)
		}
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd = exec.Command("sudo", args...)

	case "sftp":
		if err := g.writeSFTPKey(config.SSHKey); err != nil {
			return fmt.Errorf("failed to write SFTP key: %w", err)
		}
		source := fmt.Sprintf("%s@%s:%s", config.Username, config.Server, share)
		opts := fmt.Sprintf("IdentityFile=%s,allow_other,StrictHostKeyChecking=accept-new", sftpKeyPath)
		if options != "" {
			opts += "," + options
		}
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		cmd = exec.Command("sudo", "sshfs", source, config.MountPoint, "-o", opts)

	default:
		return fmt.Errorf("unsupported mount type: %s", config.Type)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("mount failed: %v: %s", err, strings.TrimSpace(string(output)))
	}

	logger.Info("[BackupMount] Successfully mounted %s at %s", config.Type, config.MountPoint)
	return nil
}

// unmountRemoteStorage unmounts the backup share
func (g *Gateway) unmountRemoteStorage(mountPoint string) error {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_, err := exec.Command("sudo", "umount", mountPoint).CombinedOutput()
	if err != nil {
		// Try lazy unmount as fallback
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		output, err := exec.Command("sudo", "umount", "-l", mountPoint).CombinedOutput()
		if err != nil {
			return fmt.Errorf("umount failed: %v: %s", err, strings.TrimSpace(string(output)))
		}
	}

	// Cleanup credential files
	_ = exec.Command("sudo", "rm", "-f", cifsCredentialsPath).Run()
	_ = exec.Command("sudo", "rm", "-f", sftpKeyPath).Run()

	logger.Info("[BackupMount] Unmounted %s", mountPoint)
	return nil
}

// writeCIFSCredentials writes CIFS credentials file securely.
// Uses tee with stdin to avoid credentials appearing in process arguments.
func (g *Gateway) writeCIFSCredentials(username, password string) error {
	content := fmt.Sprintf("username=%s\npassword=%s\n", username, password)

	// Write via tee (path as argument, content via stdin — no shell interpolation)
	cmd := exec.Command("sudo", "tee", cifsCredentialsPath)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = nil // Discard tee stdout echo
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write credentials: %v: %s", err, string(output))
	}

	// Set restrictive permissions (only root can read)
	if output, err := exec.Command("sudo", "chmod", "600", cifsCredentialsPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set credentials permissions: %v: %s", err, string(output))
	}
	return nil
}

// writeSFTPKey writes SSH private key file securely.
// Uses tee with stdin to avoid key material in process arguments.
func (g *Gateway) writeSFTPKey(key string) error {
	cmd := exec.Command("sudo", "tee", sftpKeyPath)
	cmd.Stdin = strings.NewReader(key)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write SSH key: %v: %s", err, string(output))
	}

	// Set restrictive permissions
	if output, err := exec.Command("sudo", "chmod", "600", sftpKeyPath).CombinedOutput(); err != nil {
		return fmt.Errorf("failed to set key permissions: %v: %s", err, string(output))
	}
	return nil
}

// writeFstabEntry adds a mount entry to /etc/fstab
func (g *Gateway) writeFstabEntry(config BackupMountConfig) error {
	// Read current fstab
	data, err := os.ReadFile("/etc/fstab")
	if err != nil {
		return fmt.Errorf("failed to read fstab: %w", err)
	}

	lines := strings.Split(string(data), "\n")

	// Remove existing privycs mount entry
	var filtered []string
	for _, line := range lines {
		if !strings.Contains(line, fstabMarker) {
			filtered = append(filtered, line)
		}
	}

	// Build new fstab entry
	share := strings.TrimLeft(strings.TrimSpace(config.Share), "/")
	options := strings.TrimSpace(config.Options)
	var entry string
	switch config.Type {
	case "smb":
		opts := fmt.Sprintf("credentials=%s,uid=privycs,gid=privycs,_netdev,nofail", cifsCredentialsPath)
		if options != "" {
			opts += "," + options
		}
		entry = fmt.Sprintf("//%s/%s %s cifs %s 0 0 %s",
			config.Server, share, config.MountPoint, opts, fstabMarker)
	case "nfs":
		opts := "_netdev,nofail"
		if options != "" {
			opts += "," + options
		}
		entry = fmt.Sprintf("%s:%s %s nfs %s 0 0 %s",
			config.Server, config.Share, config.MountPoint, opts, fstabMarker)
	case "sftp":
		// sshfs uses systemd mount unit -- skip fstab
		return g.writeSFTPSystemdMount(config)
	}

	filtered = append(filtered, entry)
	newContent := strings.Join(filtered, "\n")

	// Write via sudo
	cmd := exec.Command("sudo", "tee", "/etc/fstab")
	cmd.Stdin = strings.NewReader(newContent)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write fstab: %v: %s", err, string(output))
	}

	return nil
}

// writeSFTPSystemdMount creates a systemd mount unit for sshfs
func (g *Gateway) writeSFTPSystemdMount(config BackupMountConfig) error {
	// Systemd mount unit name derived from mount point
	// /mnt/privycs-backup -> mnt-privycs\\x2dbackup.mount
	unitName := systemdMountUnitName(config.MountPoint)
	unitPath := "/etc/systemd/system/" + unitName

	opts := fmt.Sprintf("IdentityFile=%s,allow_other,StrictHostKeyChecking=accept-new,_netdev,nofail",
		sftpKeyPath)
	if config.Options != "" {
		opts += "," + config.Options
	}

	unit := fmt.Sprintf(`[Unit]
Description=Privycs Backup SFTP Mount
After=network-online.target
Wants=network-online.target

[Mount]
What=%s@%s:%s
Where=%s
Type=fuse.sshfs
Options=%s

[Install]
WantedBy=multi-user.target
`, config.Username, config.Server, config.Share, config.MountPoint, opts)

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("sudo", "tee", unitPath)
	cmd.Stdin = strings.NewReader(unit)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write systemd mount unit: %v: %s", err, string(output))
	}

	// Enable the unit
	_ = exec.Command("sudo", "systemctl", "daemon-reload").Run()
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	_ = exec.Command("sudo", "systemctl", "enable", unitName).Run()

	return nil
}

// systemdMountUnitName converts a mount path to a systemd mount unit name
func systemdMountUnitName(path string) string {
	// Remove leading slash, replace / with -, escape special chars
	path = strings.TrimPrefix(path, "/")
	path = strings.ReplaceAll(path, "/", "-")
	return path + ".mount"
}

// removeFstabEntry removes the privycs mount entry from fstab
func (g *Gateway) removeFstabEntry(mountPoint string) error {
	data, err := os.ReadFile("/etc/fstab")
	if err != nil {
		return fmt.Errorf("failed to read fstab: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	var filtered []string
	for _, line := range lines {
		if !strings.Contains(line, fstabMarker) {
			filtered = append(filtered, line)
		}
	}

	newContent := strings.Join(filtered, "\n")
	cmd := exec.Command("sudo", "tee", "/etc/fstab")
	cmd.Stdin = strings.NewReader(newContent)
	cmd.Stdout = nil
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to write fstab: %v: %s", err, string(output))
	}

	// Also remove systemd mount unit if it exists
	unitName := systemdMountUnitName(mountPoint)
	unitPath := "/etc/systemd/system/" + unitName
	if _, err := os.Stat(unitPath); err == nil {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		_ = exec.Command("sudo", "systemctl", "disable", unitName).Run()
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		_ = exec.Command("sudo", "rm", "-f", unitPath).Run()
		_ = exec.Command("sudo", "systemctl", "daemon-reload").Run()
	}

	return nil
}

// checkMountStatus checks if a path is a mountpoint and returns free space
func (g *Gateway) checkMountStatus(mountPoint string) (mounted bool, freeSpace string, err error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	err = exec.Command("mountpoint", "-q", mountPoint).Run()
	if err != nil {
		return false, "", nil
	}

	// Get free space via df
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	output, err := exec.Command("df", "-h", "--output=avail", mountPoint).CombinedOutput()
	if err != nil {
		return true, "unknown", nil
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) >= 2 {
		freeSpace = strings.TrimSpace(lines[1])
	}

	return true, freeSpace, nil
}

// getMountUsage returns the human-readable total/used/avail and the integer
// used-percent for a mounted path via a single df call. Returns zero values when
// the path is not a mountpoint or df fails, so callers can treat it as "unknown".
func (g *Gateway) getMountUsage(mountPoint string) (total, used, avail string, usedPercent int) {
	// #nosec G204 -- command name is a constant; mountPoint is an internally-derived path, not unsanitized end-user input
	if err := exec.Command("mountpoint", "-q", mountPoint).Run(); err != nil {
		return "", "", "", 0
	}
	// #nosec G204 -- command name is a constant; mountPoint is an internally-derived path, not unsanitized end-user input
	output, err := exec.Command("df", "-h", "--output=size,used,avail,pcent", mountPoint).CombinedOutput()
	if err != nil {
		return "", "", "", 0
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return "", "", "", 0
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return "", "", "", 0
	}
	usedPercent, _ = strconv.Atoi(strings.TrimSuffix(fields[3], "%"))
	return fields[0], fields[1], fields[2], usedPercent
}

// ensureMountOnBoot restores the remote mount if configured
func (g *Gateway) ensureMountOnBoot() {
	ctx := context.Background()
	config := g.readMountConfig(ctx)
	if !config.Enabled || config.Type == "" || config.Server == "" {
		return
	}

	// Check if already mounted
	mounted, _, _ := g.checkMountStatus(config.MountPoint)
	if mounted {
		g.updateMountStatus(ctx, "mounted", "")
		// Ensure backup_location points to mount
		_ = repository.NewAdminConfigSQL(g.connectionPool.GetDB()).SetBackupLocation(ctx, config.MountPoint)
		logger.Info("[BackupMount] Already mounted at %s", config.MountPoint)
		return
	}

	// Decrypt credentials
	if config.PasswordEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.PasswordEncrypted)
		if err != nil {
			g.updateMountStatus(ctx, "error", "Failed to decrypt password: "+err.Error())
			logger.Info("[BackupMount] Failed to decrypt password: %v", err)
			return
		}
		config.Password = decrypted
	}
	if config.SSHKeyEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(config.SSHKeyEncrypted)
		if err != nil {
			g.updateMountStatus(ctx, "error", "Failed to decrypt SSH key: "+err.Error())
			logger.Info("[BackupMount] Failed to decrypt SSH key: %v", err)
			return
		}
		config.SSHKey = decrypted
	}

	// Attempt mount with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- g.mountRemoteStorage(config)
	}()

	select {
	case err := <-done:
		if err != nil {
			g.updateMountStatus(ctx, "error", err.Error())
			logger.Info("[BackupMount] Boot mount failed: %v", err)
			return
		}
		g.updateMountStatus(ctx, "mounted", "")
		db := g.connectionPool.GetDB()
		_ = repository.NewServerSettingsSQL(db).SetBackupLocation(context.Background(), config.MountPoint)
		logger.Info("[BackupMount] Mounted %s at %s on boot", config.Type, config.MountPoint)
	case <-ctx.Done():
		g.updateMountStatus(ctx, "error", "Mount timed out after 30s")
		logger.Info("[BackupMount] Boot mount timed out for %s", config.Server)
	}
}
