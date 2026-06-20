package dto

type CreateSpecRequest struct {
	RawInput string `json:"raw_input" validate:"required,min=10,max=4000"`
}

type SpecResponse struct {
	ID           string `json:"id"`
	ProjectID    string `json:"project_id"`
	Status       string `json:"status"`
	Architecture string `json:"architecture"`
	StackJSON    string `json:"stack_json"`
	CreatedAt    string `json:"created_at"`
}

type ScaffoldResponse struct {
	StateMD   string `json:"state_md"`
	RoadmapMD string `json:"roadmap_md"`
}
