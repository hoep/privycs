package services

// IPSec end-entity certificate issuance validation + defaulting extracted from
// cmd/gateway's HandleIssueIPSecCertificate. Pure; messages and default values
// are byte-identical to the originals. The CA lookup, serial allocation, CA-key
// decryption, certificate generation, DB write, and agent deploy all stay in the
// handler -- only the field-level decisions move here.

// ValidateIPSecCertIssue enforces the single required field common_name.
// Returns a *ValidationError (handler maps -> 400) or nil.
func ValidateIPSecCertIssue(commonName string) *ValidationError {
	if commonName == "" {
		return &ValidationError{Msg: "common_name is required"}
	}
	return nil
}

// DefaultIPSecCertType replaces an empty certificate type with the canonical
// default "client". A non-empty value passes through unchanged.
func DefaultIPSecCertType(certType string) string {
	if certType == "" {
		return "client"
	}
	return certType
}

// DefaultIPSecCertValidityDays replaces a zero validity with the canonical
// default of 365 days (1 year). A non-zero value passes through unchanged.
func DefaultIPSecCertValidityDays(days int) int {
	if days == 0 {
		return 365
	}
	return days
}

// InheritCRLDistributionPoints resolves the CRL Distribution Points for an
// end-entity certificate: the request's own list when it is set, otherwise the
// issuing CA's list when the request omitted one. This ensures end-entity certs
// carry a CDP so Windows IKEv2 can verify revocation. Byte-identical to the
// original conditional assignment (the request list is preserved when present,
// and left untouched when the CA also has none).
func InheritCRLDistributionPoints(reqCDP, caCDP []string) []string {
	if len(reqCDP) == 0 && len(caCDP) > 0 {
		return caCDP
	}
	return reqCDP
}
