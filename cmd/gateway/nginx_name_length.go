package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"
)

const (
	nginxNameLengthConf = "/etc/nginx/conf.d/privycs-server-names.conf"
	maxNginxNameBucket  = 1024 // more than the longest DNS name needs
)

var nginxNameTooLong = regexp.MustCompile(`could not build server_names_hash, you should increase server_names_hash_bucket_size: (\d+)`)

// testNginxConfig runs "nginx -t". A server name that is longer than nginx
// expects makes it refuse the whole configuration, also for all other names;
// nginx then gets more room for the names.
func testNginxConfig() ([]byte, error) {
	output, err := execCommand("sudo", "nginx", "-t").CombinedOutput()
	if err == nil {
		return output, nil
	}
	first, firstErr := output, err
	changed := false
	var previous []byte
	var readErr error
	for err != nil {
		size := 0
		if m := nginxNameTooLong.FindSubmatch(output); m != nil {
			size, _ = strconv.Atoi(string(m[1]))
		}
		if size <= 0 || size*2 > maxNginxNameBucket {
			break
		}
		if !changed {
			previous, readErr = execCommand("sudo", "cat", nginxNameLengthConf).Output()
			changed = true
		}
		content := fmt.Sprintf("# Privycs - room for long server names\nserver_names_hash_bucket_size %d;\n", size*2)
		if writeErr := writeFileWithSudo(nginxNameLengthConf, content, 0644); writeErr != nil {
			logger.Error("nginx: failed to write %s: %v", nginxNameLengthConf, writeErr)
			break
		}
		output, err = execCommand("sudo", "nginx", "-t").CombinedOutput()
	}
	if err == nil {
		logger.Info("nginx: more room for long server names (%s)", nginxNameLengthConf)
		return output, nil
	}
	if changed {
		// It did not help, for example because nginx.conf sets the value itself.
		restoreNginxNameLength(previous, readErr)
	}
	return first, firstErr
}

func restoreNginxNameLength(previous []byte, readErr error) {
	if readErr == nil && len(previous) > 0 {
		if err := writeFileWithSudo(nginxNameLengthConf, string(previous), 0644); err != nil {
			logger.Error("nginx: failed to restore %s: %v", nginxNameLengthConf, err)
		}
		return
	}
	remove := execCommand("sudo", "rm", "-f", nginxNameLengthConf)
	if err := remove.Run(); err != nil {
		logger.Error("nginx: failed to remove %s: %v", nginxNameLengthConf, err)
	}
}
