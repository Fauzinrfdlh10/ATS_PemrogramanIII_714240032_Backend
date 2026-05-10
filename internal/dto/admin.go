package dto

type SeedRunRequest struct {
	DryRun bool `json:"dry_run"`
}

type ImportRequest struct {
	Resource string                   `json:"resource" validate:"required,oneof=films studios jadwals transaksis"`
	Payload  []map[string]interface{} `json:"payload" validate:"required,min=1"`
	Async    bool                     `json:"async"`
}
