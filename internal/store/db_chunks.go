package store

import (
	"errors"
	"math"

	"github.com/google/uuid"
)

const (
	// Chunk tuning (safe defaults)
	minChunkSize = 2 * 1024 * 1024  // 2MB
	maxChunkSize = 16 * 1024 * 1024 // 16MB
	maxChunks    = 32
)

// --------------------
// Chunk Strategy
// --------------------

// CalculateOptimalChunks
// totalSize == 0 → single chunk (stream mode)
func CalculateOptimalChunks(totalSize int64) int {
	if totalSize <= 0 {
		return 1
	}

	chunks := int(math.Ceil(float64(totalSize) / float64(maxChunkSize)))

	if chunks < 1 {
		chunks = 1
	}
	if chunks > maxChunks {
		chunks = maxChunks
	}

	return chunks
}

// --------------------
// Create / Rebuild Chunks
// --------------------

// CreateChunksSafe
// - Handles dynamic chunk count
// - Resume-safe
// - Can be called multiple times safely
func (m *DBManager) CreateChunksSafe(
	downloadID string,
	totalSize int64,
) error {
	existing, err := m.GetChunks(downloadID)
	if err == nil && len(existing) > 0 {
		// ရှိပြီးသားဆိုရင် ဘာမှမလုပ်တော့ဘဲ ပြန်ထွက်ပါ
		return nil
	}

	_, _ = m.db.Exec(`DELETE FROM download_chunks WHERE download_id = ?`, downloadID)

	// 1️⃣ Single-worker fallback (unknown size)
	if totalSize <= 0 {
		return m.createSingleChunk(downloadID)
	}

	// 3️⃣ Calculate chunk layout
	chunkCount := CalculateOptimalChunks(totalSize)
	chunkSize := totalSize / int64(chunkCount)

	for i := 0; i < chunkCount; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1

		if i == chunkCount-1 {
			end = totalSize - 1
		}

		_, err := m.db.Exec(`
			INSERT INTO download_chunks
			(id, download_id, chunk_index, start_byte, end_byte, downloaded)
			VALUES (?, ?, ?, ?, ?, 0)
		`,
			uuid.New().String(),
			downloadID,
			i,
			start,
			end,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// --------------------
// Resume-safe helpers
// --------------------

func (m *DBManager) createSingleChunk(downloadID string) error {
	// Clear any invalid chunks first
	_ = m.DeleteChunks(downloadID)

	_, err := m.db.Exec(`
		INSERT INTO download_chunks
		(id, download_id, chunk_index, start_byte, end_byte, downloaded)
		VALUES (?, ?, 0, 0, -1, 0)
	`,
		uuid.New().String(),
		downloadID,
	)

	return err
}

func (m *DBManager) DeleteChunks(downloadID string) error {
	_, err := m.db.Exec(`
		DELETE FROM download_chunks WHERE download_id = ?
	`, downloadID)
	return err
}

// --------------------
// Chunk Queries
// --------------------

func (m *DBManager) GetChunks(downloadID string) ([]ChunkRecord, error) {
	rows, err := m.db.Query(`
		SELECT id, download_id, chunk_index,
		       start_byte, end_byte, downloaded
		FROM download_chunks
		WHERE download_id = ?
		ORDER BY chunk_index ASC
	`, downloadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chunks []ChunkRecord
	for rows.Next() {
		var c ChunkRecord
		if err := rows.Scan(
			&c.ID,
			&c.DownloadID,
			&c.ChunkIndex,
			&c.StartByte,
			&c.EndByte,
			&c.Downloaded,
		); err != nil {
			return nil, err
		}
		chunks = append(chunks, c)
	}

	if len(chunks) == 0 {
		return nil, errors.New("no chunks found")
	}

	return chunks, nil
}

// --------------------
// Progress Updates
// --------------------

func (m *DBManager) UpdateChunkProgress(chunkID string, downloaded int64) error {
	_, err := m.db.Exec(`
		UPDATE download_chunks
		SET downloaded = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, downloaded, chunkID)
	return err
}

func (m *DBManager) DeleteChunksByDownloadID(downloadID string) error {
	// ဒေါင်းလော့အသစ်ပြန်စတိုင်း အဟောင်းတွေကို ရှင်းပစ်ဖို့အတွက် သုံးတာပါ
	_, err := m.db.Exec(`DELETE FROM download_chunks WHERE download_id = ?`, downloadID)
	return err
}

func (m *DBManager) GetTotalDownloaded(downloadID string) (int64, error) {
	var total int64
	err := m.db.QueryRow(`
    SELECT COALESCE(SUM(downloaded), 0) 
    FROM download_chunks 
    WHERE download_id = ?`,
		downloadID,
	).Scan(&total)
	return total, err
}
