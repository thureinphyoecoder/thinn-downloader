package store

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

type DBManager struct {
	db *sql.DB
}

// --------------------
// Init
// --------------------

func NewDBManager(dbPath string) (*DBManager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	_, _ = db.Exec(`PRAGMA foreign_keys = ON;`)

	_, _ = db.Exec(`PRAGMA journal_mode = WAL;`)
	_, _ = db.Exec(`PRAGMA busy_timeout = 5000;`)

	m := &DBManager{db: db}

	if err := m.createTables(); err != nil {
		return nil, err
	}
	if err := m.runMigrations(); err != nil {
		return nil, err
	}

	return m, nil
}

// --------------------
// Schema
// --------------------

func (m *DBManager) createTables() error {
	_, err := m.db.Exec(`
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS downloads (
		id TEXT PRIMARY KEY,
		file_name TEXT NOT NULL,
		url TEXT NOT NULL,
		status TEXT NOT NULL,
		total_size INTEGER NOT NULL,
		downloaded_size INTEGER NOT NULL DEFAULT 0,
		speed INTEGER NOT NULL DEFAULT 0,
		eta INTEGER NOT NULL DEFAULT -1,
		error_message TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS download_chunks (
		id TEXT PRIMARY KEY,
		download_id TEXT NOT NULL,
		chunk_index INTEGER NOT NULL,
		start_byte INTEGER NOT NULL,
		end_byte INTEGER NOT NULL,
		downloaded INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (download_id) REFERENCES downloads(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_chunks_download_id ON download_chunks(download_id);
	`)
	return err
}

func (m *DBManager) runMigrations() error {
	// Safe no-op migrations
	_, _ = m.db.Exec(`ALTER TABLE downloads ADD COLUMN speed INTEGER NOT NULL DEFAULT 0`)
	_, _ = m.db.Exec(`ALTER TABLE downloads ADD COLUMN eta INTEGER NOT NULL DEFAULT -1`)
	return nil
}

func (m *DBManager) GetAllDownloads() ([]DownloadRecord, error) {
	rows, err := m.db.Query(`
		SELECT id, file_name, url, status,
		       total_size, downloaded_size,
		       speed, eta,
		       error_message, created_at, updated_at
		FROM downloads
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DownloadRecord
	for rows.Next() {
		var r DownloadRecord
		if err := rows.Scan(
			&r.ID,
			&r.FileName,
			&r.URL,
			&r.Status,
			&r.TotalSize,
			&r.DownloadedSize,
			&r.Speed,
			&r.ETA,
			&r.ErrorMessage,
			&r.CreatedAt,
			&r.UpdatedAt,
		); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, nil
}

// --------------------
// CRUD
// --------------------

func (m *DBManager) CreateDownload(id, fileName, url string, totalSize int64) error {
	if id == "" || fileName == "" || url == "" {
		return errors.New("invalid download data")
	}
	existing, _ := m.GetDownloadByURL(url)
	if existing != nil {
		return nil // ရှိပြီးသားမို့လို့ အသစ်မဆောက်တော့ဘူး
	}

	_, err := m.db.Exec(`
		INSERT INTO downloads
		(id, file_name, url, status, total_size, downloaded_size)
		VALUES (?, ?, ?, 'pending', ?, 0)
	`, id, fileName, url, totalSize)

	return err
}

// UpdateProgress က Video ဒေါင်းလုဒ်တွေအတွက် percent (0-100) ကို သိမ်းပေးဖို့ပါ
func (db *DBManager) UpdateProgress(id string, percent float64) error {
	query := `UPDATE downloads SET downloaded_size = ? WHERE id = ?`
	// 💡 Video တွေမှာ downloaded_size နေရာမှာ percent ကို ခဏ သိမ်းထားတာမျိုး
	// ဒါမှမဟုတ် field အသစ် ဆောက်ထားရင် အဲဒီနေရာမှာ update လုပ်ပါ
	_, err := db.db.Exec(query, int64(percent), id)
	return err
}

func (m *DBManager) UpdateTotalSize(id string, totalSize int64) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET total_size = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, totalSize, id)
	return err
}

func (m *DBManager) UpdateDownloadProgress(id string, downloaded int64, speed int64, eta int64) error {
	query := `
		UPDATE downloads 
		SET downloaded_size = ?, 
		    speed = ?, 
		    eta = ?, 
		    updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?`
	_, err := m.db.Exec(query, downloaded, speed, eta, id)
	return err
}

func (m *DBManager) UpdateStatus(id string, status string) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, status, id)
	return err
}

func (m *DBManager) UpdateSpeedETA(
	id string,
	speed int64,
	eta int64,
) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET speed = ?, eta = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, speed, eta, id)
	return err
}

// UpdateFileName updates download file name (used by video engine)
func (m *DBManager) UpdateFileName(id string, fileName string) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET file_name = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, fileName, id)
	return err
}

func (m *DBManager) MarkFailed(id string, msg string) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET status = 'failed',
		    error_message = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, msg, id)
	return err
}

func (m *DBManager) DeleteDownload(id string) error {
	res, err := m.db.Exec(`DELETE FROM downloads WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("download not found")
	}
	return nil
}

// --------------------
// Resume / Consistency helpers
// --------------------

// Disk is truth if larger than DB
func (m *DBManager) NormalizeDownloadedSize(
	id string,
	actualFileSize int64,
) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET downloaded_size = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND downloaded_size < ?
	`, actualFileSize, id, actualFileSize)
	return err
}

// Auto mark completed when possible
func (m *DBManager) NormalizeStatus(id string) error {
	_, err := m.db.Exec(`
		UPDATE downloads
		SET status =
			CASE
				WHEN total_size > 0 AND downloaded_size >= total_size
				THEN 'completed'
				ELSE status
			END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, id)
	return err
}

// --------------------
// Transactions
// --------------------

func (m *DBManager) WithTx(fn func(tx *sql.Tx) error) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (m *DBManager) GetDownload(id string) (*DownloadRecord, error) {
	row := m.db.QueryRow(`
		SELECT id, file_name, url, status,
		       total_size, downloaded_size,
		       speed, eta,
		       error_message, created_at, updated_at
		FROM downloads
		WHERE id = ?
	`, id)

	var r DownloadRecord
	err := row.Scan(
		&r.ID,
		&r.FileName,
		&r.URL,
		&r.Status,
		&r.TotalSize,
		&r.DownloadedSize,
		&r.Speed,
		&r.ETA,
		&r.ErrorMessage,
		&r.CreatedAt,
		&r.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("download not found")
		}
		return nil, err
	}

	return &r, nil
}

func (db *DBManager) GetDownloadedSize(downloadID string) (int64, error) {
	var size int64
	err := db.db.QueryRow(
		`SELECT COALESCE(SUM(downloaded), 0)
		 FROM download_chunks
		 WHERE download_id = ?`,
		downloadID,
	).Scan(&size)
	return size, err
}

// 💡 URL ကိုကြည့်ပြီး ရှိပြီးသား Record ကို ပြန်ရှာပေးခြင်း (Resume အတွက် အရေးကြီး)
func (m *DBManager) GetDownloadByURL(url string) (*DownloadRecord, error) {
	row := m.db.QueryRow(`
		SELECT id, file_name, url, status,
           total_size, downloaded_size,
           speed, eta,
           error_message, created_at, updated_at
		FROM downloads 
		WHERE url = ? LIMIT 1
	`, url)

	var r DownloadRecord
	err := row.Scan(
		&r.ID,
		&r.FileName,
		&r.URL,
		&r.Status,
		&r.TotalSize,
		&r.DownloadedSize,
		&r.Speed,
		&r.ETA,
		&r.ErrorMessage,
		&r.CreatedAt,
		&r.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // Error အဖြစ်မသတ်မှတ်ဘဲ မတွေ့ဘူးလို့ပဲ ပြန်ပေးမယ်
		}
		return nil, err
	}

	return &r, nil
}
