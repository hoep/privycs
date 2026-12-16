package main

import (
	"fmt"
	"net/http"
)

// siteOfflineCode marks the answer of an interface delete that was refused
// because the interface's site is not connected. The console recognises it
// and offers to remove the interface from the console only.
const siteOfflineCode = "site_offline"

// interfaceDeleteBlockedOffline refuses to delete an interface whose site is
// not connected, unless the request carries ?force=true. Only the site can
// stop the interface and remove its files; without it the delete would drop
// the database row while the interface keeps running on the server, no longer
// shown in the console. Returns true when it has answered the request.
func (g *Gateway) interfaceDeleteBlockedOffline(w http.ResponseWriter, r *http.Request, agentID, interfaceName string) bool {
	if r.URL.Query().Get("force") == "true" || g.GetAgentByID(agentID) != nil {
		return false
	}
	respondWithJSON(w, http.StatusConflict, map[string]interface{}{
		"success": false,
		"code":    siteOfflineCode,
		"message": fmt.Sprintf("Site %s is offline, so %s cannot be removed from it. "+
			"Delete with force to remove it from the console only; it then keeps running on that server until you remove it there.",
			agentID, interfaceName),
	})
	return true
}
