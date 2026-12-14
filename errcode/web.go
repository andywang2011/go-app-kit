package errcode

// Generic web error codes: transient failure, authentication, parameters,
// signatures, permissions and missing records. Domain codes (uploads, content
// moderation, passwords, captchas, ...) belong to the application.
var (
	// WebNetworkBusy is a generic transient failure code.
	WebNetworkBusy = &ErrCode{Code: 40000, Key: "web.network_busy"}
	// WebAuthInfoFailed is returned when authentication info cannot be resolved.
	WebAuthInfoFailed = &ErrCode{Code: 40001, Key: "web.auth_info_failed"}
	// WebTokenExpired is returned when the session token is missing/expired.
	WebTokenExpired = &ErrCode{Code: 40003, Key: "web.token_expired"}
	// WebInvalidParam is returned when request parameters fail validation.
	WebInvalidParam = &ErrCode{Code: 40100, Key: "web.invalid_param"}
	// WebInvalidSign is returned when a request signature is invalid.
	WebInvalidSign = &ErrCode{Code: 40101, Key: "web.invalid_sign"}
	// WebRoleNoPermission is returned when the role lacks permission.
	WebRoleNoPermission = &ErrCode{Code: 40107, Key: "web.role_no_permission"}
	// WebUserForbidden is returned when the user is forbidden.
	WebUserForbidden = &ErrCode{Code: 40108, Key: "web.user_forbidden"}
	// WebNoRecord is returned when no matching record exists.
	WebNoRecord = &ErrCode{Code: 40111, Key: "web.no_record"}
)
