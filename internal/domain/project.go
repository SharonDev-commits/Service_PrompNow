package domain

import "time"

// Project agrupa as Specs geradas para uma mesma iniciativa/produto.
type Project struct {
	ID          string
	TenantID    string
	OwnerID     string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
