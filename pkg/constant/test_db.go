package constant

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

const (
	OrderByTestID    = ColumnTestID
	OrderByDescTest  = ColumnDescTest
	OrderByCreatedAt = "created_at"
	OrderByUpdatedAt = "updated_at"
	OrderDirAsc      = "asc"
	OrderDirDesc     = "desc"
)

const (
	MessageInvalidOrderBy  = "order_by must be one of: test_id, desc_test, created_at, updated_at"
	MessageInvalidOrderDir = "order_dir must be one of: asc, desc"
)

const (
	// MaxDescTestLength matches the varchar(255) column. Counted in characters.
	MaxDescTestLength = 255
)

const (
	MessageDescTestRequired  = "desc_test is required"
	MessageDescTestTooLong   = "desc_test must be at most 255 characters"
	MessageMineRequiresLogin = "sign in to filter by your own data"
	MessageDeleteOwnDataOnly = "you can only delete data you created"
	MessageGuestLimitReached = "Guest change limit reached. Sign in or create a free account for a bigger limit and the ability to delete your own data."
	MessageGuestDailyClosed  = "Guest changes are closed for today. Sign in or create a free account to keep making changes."
	MessageUserLimitReached  = "You have reached your change limit for now. Please try again later."
	MessageDailyLimitReached = "This demo has reached its change limit for today. Please try again tomorrow."
	MessageEmailDailyLimit   = "Email sending is paused for today. Please try again tomorrow."
)

// CodeGuestLimit tells clients that signing in would lift the limit, so the
// frontend can offer login instead of a plain error.
const CodeGuestLimit = "ERR_GUEST_LIMIT"
