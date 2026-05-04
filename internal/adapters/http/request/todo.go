package request

type TodoCreateRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

type TodoUpdateRequest struct {
	Title       string `json:"title" validate:"required,min=1,max=255"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}
