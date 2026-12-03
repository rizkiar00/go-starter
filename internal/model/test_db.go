package model

import "time"

type CreateTestDBRequest struct {
	DescTest *string `json:"desc_test"`
}

type UpdateTestDBRequest struct {
	DescTest *string `json:"desc_test"`
}

type TestDBResponse struct {
	TestID   string `json:"test_id"`
	DescTest string `json:"desc_test"`
	// CreatedBy and UpdatedBy are usernames; null means a guest, unless
	// UpdatedByHidden is set.
	CreatedBy *string    `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedBy *string    `json:"updated_by"`
	UpdatedAt *time.Time `json:"updated_at"`
	// UpdatedByHidden is true when another signed-in user made the last change:
	// only admins and that user see the name.
	UpdatedByHidden bool `json:"updated_by_hidden"`
	// CanDelete tells the caller whether it may delete this row.
	CanDelete bool `json:"can_delete"`
}

type TestDBListRequest struct {
	Page     int
	Limit    int
	OrderBy  string
	OrderDir string
	// Mine limits the list to rows the signed-in caller created.
	Mine bool
}

type TestDBFindAllOption struct {
	Limit    int
	Offset   int
	OrderBy  string
	OrderDir string
	// Creators limits the list by who created the rows; nil lists every row.
	Creators *TestDBCreators
}

// TestDBCreators selects rows by creator: rows created by guests, rows
// created by one user, or both.
type TestDBCreators struct {
	Guests bool
	UserID string
}

type TestDBListResponse struct {
	Data []TestDBResponse `json:"data"`
	Meta PaginationMeta   `json:"meta"`
}

type PaginationMeta struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Total      int64  `json:"total"`
	TotalPages int    `json:"total_pages"`
	OrderBy    string `json:"order_by"`
	OrderDir   string `json:"order_dir"`
}
