// AUTO-GENERATED — do not edit manually.
// Re-run `make sdk-go` (or `make sdk-all`) to update.
// Source of truth: @readonly annotations in hostafrica-api.smithy

package hasdk

// RetryablePaths is the set of API paths that are safe to retry on failure.
var RetryablePaths = map[string]struct{}{
	"/hosting/list-crons": {},
	"/hosting/get-database": {},
	"/hosting/list-databases": {},
	"/hosting/get-db-user": {},
	"/hosting/list-db-users": {},
	"/hosting/list-db-user-databases": {},
	"/hosting/list-db-users-for-database": {},
	"/hosting/download-file": {},
	"/hosting/list-files": {},
	"/hosting/get-file-stat": {},
	"/hosting/list-emails": {},
	"/hosting/get-email-quota": {},
	"/hosting/get-session": {},
	"/hosting/get-session-state": {},
	"/hosting/get-session-user-config": {},
	"/hosting/get-session-user-usage": {},
	"/hosting/list-site-backups": {},
	"/hosting/list-subdomains": {},
	"/hosting/list-wordpress-locations": {},
	"/hosting/get-wordpress-config": {},
	"/hosting/get-wordpress-options": {},
	"/hosting/list-wordpress-users": {},
	"/hosting/get-wordpress": {},
	"/vps/list-vps-services": {},
	"/vps/get-details": {},
	"/vps/get-encrypted-password": {},
	"/vps/get-config": {},
	"/vps/novnc-console": {},
	"/vps/list-backups": {},
	"/vps/list-backup-schedules": {},
	"/vps/list-snapshot-jobs": {},
	"/vps/list-snapshots": {},
	"/vps/list-firewall-rules": {},
	"/vps/list-power-tasks": {},
	"/vps/list-notifications": {},
	"/vps/list-isos": {},
	"/vps/list-reinstall-images": {},
	"/vps/get-catalogue": {},
	"/vps/validate-pricing": {},
	"/vps/list-orders": {},
	"/billing/list-invoices": {},
	"/billing/get-invoice-details": {},
	"/dns/list-rdns-records": {},
	"/domain/check-availability": {},
	"/domain/suggest": {},
	"/domain/list-domains": {},
	"/domain/list-domains-requiring-data": {},
	"/domain/get-domain": {},
	"/domain/get-domain-contacts": {},
	"/dns/list-zones": {},
	"/dns/list-create-candidates": {},
	"/dns/get-zone": {},
	"/domain/list-redirects": {},
	"/domain/get-redirect-details": {},
	"/domain/list-dnssec-records": {},
	"/hmail/list-hmail-services": {},
	"/hmail/list-hmail-accounts": {},
	"/hmail/get-hmail-quota": {},
	"/hmail/get-hmail-service-info": {},
	"/hmail/list-hmail-aliases": {},
	"/hmail/list-hmail-forwarders": {},
	"/hmail/get-hmail-connection-info": {},
}

// IsRetryable reports whether path is safe to retry.
func IsRetryable(path string) bool {
	_, ok := RetryablePaths[path]
	return ok
}
