package domain

type WorkstreamStatus string

const (
	WorkstreamPending    WorkstreamStatus = "pending"
	WorkstreamInProgress WorkstreamStatus = "in_progress"
	WorkstreamDone       WorkstreamStatus = "done"
	WorkstreamBlocked    WorkstreamStatus = "blocked"
)

// Workstream é uma unidade de trabalho independente derivada de uma Spec,
// consumida por motores de execução autônomos (ex: gsd-core) via os
// arquivos de controle STATE.md / .planning/ROADMAP.md.
type Workstream struct {
	ID        string
	SpecID    string
	Title     string
	DependsOn []string
	Status    WorkstreamStatus
	Order     int
}
