package models

type GlobalContextEntry struct {
	Value       any            `json:"value"`
	Projections map[string]any `json:"projections,omitempty"`
}

type Parameters struct {
	Kubernetes    Kubernetes                    `json:"kubernetes"`
	Context       Context                       `json:"context"`
	Variables     map[string]interface{}        `json:"variables"`
	GlobalContext map[string]GlobalContextEntry `json:"globalContext,omitempty"`
	Flags         Flags                         `json:"flags"`
	ImageData     map[string]ImageData          `json:"imageData"`
}
