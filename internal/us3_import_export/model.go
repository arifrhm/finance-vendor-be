package us3_import_export

type ImportRequest struct {
	FileType string `json:"file_type"` // csv or xlsx
	Data     []byte `json:"data"`
}

type ExportRequest struct {
	FileType string `json:"file_type"` // csv or xlsx
}
