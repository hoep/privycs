package main

import (
	"errors"
	"net/http"
)

// siteOfflineMessage is what the console shows when a change needs a site
// that is not connected. Before it, the same situation answered 404 "Agent not
// found or not connected", 503 "Agent not connected" or 500 "failed to send
// command to agent", depending on the handler, and the last one never said
// that the site was the reason.
const siteOfflineMessage = "The site is offline. Try again once it has reconnected."

// respondSiteOffline refuses a request that needs the site's agent while that
// agent is not connected. Every such refusal answers 409 with code
// site_offline, so the console and API scripts can tell it apart from a
// failure of the change itself.
func respondSiteOffline(w http.ResponseWriter) {
	respondSiteOfflineWith(w, siteOfflineMessage)
}

// respondSiteOfflineWith is respondSiteOffline with a message that says more,
// such as which of two sites is offline.
func respondSiteOfflineWith(w http.ResponseWriter, message string) {
	respondWithJSON(w, http.StatusConflict, map[string]interface{}{
		"success": false,
		"code":    siteOfflineCode,
		"message": message,
	})
}

// isAgentOffline reports whether a send failed because the agent has no open
// connection, as opposed to the agent failing the command.
func isAgentOffline(err error) bool {
	return errors.Is(err, ErrAgentNotFound) || errors.Is(err, ErrConnectionClosed)
}

// siteTimeoutCode marks a command the site did not answer in time.
const siteTimeoutCode = "site_timeout"

// siteCommandError is the reason a site gave for not carrying out a command.
type siteCommandError string

func (e siteCommandError) Error() string { return string(e) }

// respondAgentCommandError answers a failed agent command: 409 site_offline
// when the agent is not connected, 504 site_timeout when it did not answer in
// time (the change may still be carried out), otherwise 500 with the reason the
// site gave.
func respondAgentCommandError(w http.ResponseWriter, err error) {
	if isAgentOffline(err) {
		respondSiteOffline(w)
		return
	}
	if errors.Is(err, ErrCommandTimeout) {
		respondWithJSON(w, http.StatusGatewayTimeout, map[string]interface{}{
			"success": false,
			"code":    siteTimeoutCode,
			"message": "The site did not answer in time. The change may still be carried out; check the status in a moment.",
		})
		return
	}
	var reason siteCommandError
	if errors.As(err, &reason) && reason != "" {
		respondWithError(w, http.StatusInternalServerError, "The site could not carry out the command: "+reason.Error(), nil)
		return
	}
	respondWithError(w, http.StatusInternalServerError, "failed to send command to agent", nil)
}
