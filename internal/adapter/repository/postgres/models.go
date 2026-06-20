package postgres

import "time"

// Os modelos GORM ficam isolados nesta camada de adapter. Conversões
// explícitas (toDomain/from*Domain) evitam que detalhes de persistência
// "vacem" para as regras de negócio (internal/usecase e internal/domain).

type ProjectModel struct {
	ID          string `gorm:"type:uuid;primaryKey"`
	TenantID    string `gorm:"type:uuid;index:idx_project_tenant;not null"`
	OwnerID     string `gorm:"type:uuid;not null"`
	Name        string `gorm:"size:120;not null"`
	Description string `gorm:"size:500"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (ProjectModel) TableName() string { return "projects" }

type SpecModel struct {
	ID           string `gorm:"type:uuid;primaryKey"`
	TenantID     string `gorm:"type:uuid;index:idx_spec_tenant;not null"`
	ProjectID    string `gorm:"type:uuid;index;not null"`
	RawInput     string `gorm:"type:text;not null"`
	Architecture string `gorm:"size:60"`
	StackJSON    string `gorm:"type:jsonb"`
	Status       string `gorm:"size:20;not null;default:draft"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (SpecModel) TableName() string { return "specs" }
