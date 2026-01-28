package store

type DownloadRecord struct {
	ID             string  `json:"id"`
	FileName       string  `json:"file_name"`
	URL            string  `json:"url"`
	Status         string  `json:"status"`
	TotalSize      int64   `json:"total_size"`
	DownloadedSize int64   `json:"downloaded_size"`
	Speed          int64   `json:"speed"`
	ETA            int64   `json:"eta"`
	ErrorMessage   *string `json:"error_message"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type ChunkRecord struct {
	ID         string `json:"id"`
	DownloadID string `json:"download_id"`
	ChunkIndex int    `json:"chunk_index"`
	StartByte  int64  `json:"start_byte"`
	EndByte    int64  `json:"end_byte"`
	Downloaded int64  `json:"downloaded"`
}
