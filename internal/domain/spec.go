package domain

import "time"

type SpecStatus string

const (
	SpecStatusDraft    SpecStatus = "draft"
	SpecStatusRefining SpecStatus = "refining"
	SpecStatusApproved SpecStatus = "approved"
	SpecStatusArchived SpecStatus = "archived"
)

// Spec é o resultado da tradução de uma ideia em linguagem natural ("vibe")
// para uma especificação técnica estruturada (arquitetura, stack, infra).
type Spec struct {
	ID           string
	TenantID     string
	ProjectID    string
	RawInput     string
	Architecture string // ex: "hexagonal", "layered"
	StackJSON    string // payload estruturado (linguagens, frameworks, infra)
	Status       SpecStatus
	Workstreams  []Workstream
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
