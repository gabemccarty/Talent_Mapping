package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/cloudsqlconn"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// TalentMap is a saved map (company + profiles) for shareable links.
// DataVersion: 1 = legacy, 2+ = current (rich experience descriptions, email/notes, etc.). Used so frontend can prompt refresh.
type TalentMap struct {
	ID          string    `json:"id"`
	Slug        string    `json:"slug"`
	CompanyName string    `json:"company_name"`
	Profiles    []Profile `json:"profiles"`
	DataVersion int       `json:"data_version"`
	CreatedAt   time.Time `json:"created_at"`
}

// Profile matches the enriched profile shape used by the frontend.
type Profile struct {
	LinkedInURL string          `json:"linkedin_url"`
	Name        string          `json:"name,omitempty"`
	Headline    string          `json:"headline,omitempty"`
	Location    string          `json:"location,omitempty"`
	Title       string          `json:"title,omitempty"`
	Company     string          `json:"company,omitempty"`
	About       string          `json:"about,omitempty"`
	Experience  []ExperienceRow `json:"experience,omitempty"`
	Skills      []string        `json:"skills,omitempty"`
	Email       string          `json:"email,omitempty"`
	Notes       string          `json:"notes,omitempty"`
}

// ExperienceRow is one experience entry (includes rich description: teams, orgs, reporting).
type ExperienceRow struct {
	Title       string `json:"title,omitempty"`
	Company     string `json:"company,omitempty"`
	Duration    string `json:"duration,omitempty"`
	Description string `json:"description,omitempty"`
}

var (
	db        *sql.DB
	dbDriver  string // "postgres" or "mysql"
	noDB      bool
	initErr   error
	initMu    sync.Mutex
	slugRe    = regexp.MustCompile(`[^a-z0-9-]+`)
)

func init() {
	// Try Postgres first (DATABASE_URL or INSTANCE_CONNECTION_NAME + DB_USER + DB_NAME + optional DB_PASSWORD)
	conn := os.Getenv("DATABASE_URL")
	if conn == "" {
		instance := strings.TrimSpace(os.Getenv("INSTANCE_CONNECTION_NAME"))
		dbUser := strings.TrimSpace(os.Getenv("DB_USER"))
		dbName := strings.TrimSpace(os.Getenv("DB_NAME"))
		dbPassword := strings.TrimSpace(os.Getenv("DB_PASSWORD"))
		if dbPassword == "" {
			dbPassword = strings.TrimSpace(os.Getenv("PGPASSWORD"))
		}
		if instance != "" && dbUser != "" && dbName != "" {
			conn = "user=" + dbUser + " dbname=" + dbName + " host=/cloudsql/" + instance + " sslmode=disable"
			if dbPassword != "" {
				esc := strings.ReplaceAll(dbPassword, "'", "''")
				conn += " password='" + esc + "'"
			}
		}
	}
	if conn != "" {
		var err error
		db, err = sql.Open("postgres", conn)
		if err != nil {
			noDB = true
			initErr = fmt.Errorf("open: %w", err)
			return
		}
		db.SetMaxOpenConns(5)
		db.SetMaxIdleConns(2)
		if err := db.Ping(); err != nil {
			db.Close()
			db = nil
			noDB = true
			initErr = fmt.Errorf("ping: %w", err)
			return
		}
		dbDriver = "postgres"
		if err := ensureSchemaPostgres(context.Background()); err != nil {
			db.Close()
			db = nil
			noDB = true
			dbDriver = ""
			initErr = fmt.Errorf("schema: %w", err)
			return
		}
		return
	}
	// No Postgres config; will try MySQL in EnsureDB when MYSQL_* are set
	noDB = true
	initErr = fmt.Errorf("set DATABASE_URL (or INSTANCE_CONNECTION_NAME+DB_USER+DB_NAME) for Postgres, or set MYSQL_INSTANCE_CONNECTION_NAME+MYSQL_DB_USER+MYSQL_DB_NAME for MySQL")
}

// EnsureDB initializes the database connection if using MySQL (needs context for Cloud SQL connector).
// Call from main or on first request. Safe to call multiple times.
func EnsureDB(ctx context.Context) error {
	initMu.Lock()
	defer initMu.Unlock()
	if db != nil {
		return nil
	}
	if !noDB {
		return nil
	}
	instance := strings.TrimSpace(os.Getenv("MYSQL_INSTANCE_CONNECTION_NAME"))
	dbUser := strings.TrimSpace(os.Getenv("MYSQL_DB_USER"))
	dbName := strings.TrimSpace(os.Getenv("MYSQL_DB_NAME"))
	if dbUser == "" || dbName == "" {
		return nil
	}
	var dsn string
	if instance == "" {
		// Local: connect via proxy at localhost:3306 (run apps-platform app connect-db first)
		dsn = fmt.Sprintf("%s@tcp(localhost:3306)/%s?parseTime=true", dbUser, dbName)
	} else {
		// Cloud: Cloud SQL connector with IAM auth (no password)
		dialer, err := cloudsqlconn.NewDialer(ctx,
			cloudsqlconn.WithIAMAuthN(),
			cloudsqlconn.WithDefaultDialOptions(cloudsqlconn.WithPrivateIP()))
		if err != nil {
			initErr = fmt.Errorf("mysql dialer: %w", err)
			return initErr
		}
		mysql.RegisterDialContext("cloudsql", func(ctx context.Context, addr string) (net.Conn, error) {
			return dialer.Dial(ctx, instance)
		})
		dsn = fmt.Sprintf("%s@cloudsql(%s)/%s?parseTime=true", dbUser, instance, dbName)
	}
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		initErr = fmt.Errorf("mysql open: %w", err)
		return initErr
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		db = nil
		initErr = fmt.Errorf("mysql ping: %w", err)
		return initErr
	}
	if err := ensureSchemaMySQL(ctx); err != nil {
		db.Close()
		db = nil
		initErr = fmt.Errorf("mysql schema: %w", err)
		return initErr
	}
	dbDriver = "mysql"
	noDB = false
	initErr = nil
	return nil
}

func ensureSchemaPostgres(ctx context.Context) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS talent_maps (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			slug TEXT UNIQUE NOT NULL,
			company_name TEXT NOT NULL,
			data JSONB NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		);
		CREATE UNIQUE INDEX IF NOT EXISTS talent_maps_slug_idx ON talent_maps(slug);
	`)
	if err != nil {
		return err
	}
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN IF NOT EXISTS profile_count INT NOT NULL DEFAULT 0`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN IF NOT EXISTS data_version INT DEFAULT 1`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN IF NOT EXISTS in_talent_map_list BOOLEAN NOT NULL DEFAULT false`)
	return nil
}

func ensureSchemaMySQL(ctx context.Context) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS talent_maps (
			id VARCHAR(36) PRIMARY KEY,
			slug VARCHAR(255) UNIQUE NOT NULL,
			company_name VARCHAR(512) NOT NULL,
			data JSON NOT NULL,
			profile_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}
	// Add profile_count if table already existed without it (ignore duplicate column)
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN profile_count INT NOT NULL DEFAULT 0`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN data_version INT DEFAULT 1`)
	_, _ = db.ExecContext(ctx, `ALTER TABLE talent_maps ADD COLUMN in_talent_map_list TINYINT(1) NOT NULL DEFAULT 0`)
	return nil
}

// DBStatus returns a short reason why the DB is unavailable (empty if available).
func DBStatus() string {
	if !noDB {
		return ""
	}
	if initErr != nil {
		return initErr.Error()
	}
	return "database not configured"
}

func HasDB() bool {
	return !noDB && db != nil
}

func SaveMap(ctx context.Context, companyName string, slugHint string, profiles []Profile, dataVersion int) (id string, slug string, err error) {
	if err := EnsureDB(ctx); err != nil {
		return "", "", err
	}
	if !HasDB() {
		return "", "", fmt.Errorf("database not configured: set DATABASE_URL or MYSQL_* env vars")
	}
	if dataVersion < 1 {
		dataVersion = 1
	}
	slug = strings.TrimSpace(slugHint)
	if slug == "" {
		base := slugify(companyName)
		if base == "" {
			base = "map"
		}
		b := make([]byte, 4)
		if _, err := rand.Read(b); err != nil {
			slug = fmt.Sprintf("%s-%d", base, time.Now().UnixNano()%100000)
		} else {
			slug = base + "-" + hex.EncodeToString(b)
		}
		slug = uniqueSlug(ctx, slug)
	}
	data, err := json.Marshal(profiles)
	if err != nil {
		return "", "", err
	}
	if dbDriver == "mysql" {
		id, slug, err = saveMapMySQL(ctx, slug, companyName, data, dataVersion)
	} else {
		id, slug, err = saveMapPostgres(ctx, slug, companyName, data, dataVersion)
	}
	return id, slug, err
}

func saveMapPostgres(ctx context.Context, slug, companyName string, data []byte, dataVersion int) (id, slugOut string, err error) {
	profileCount := 0
	if len(data) > 0 {
		var profiles []Profile
		if json.Unmarshal(data, &profiles) == nil {
			profileCount = len(profiles)
		}
	}
	err = db.QueryRowContext(ctx,
		`INSERT INTO talent_maps (slug, company_name, data, profile_count, data_version) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (slug) DO UPDATE SET company_name = $2, data = $3, profile_count = $4, data_version = $5, created_at = NOW()
		 RETURNING id::text, slug`,
		slug, companyName, data, profileCount, dataVersion,
	).Scan(&id, &slugOut)
	return id, slugOut, err
}

func saveMapMySQL(ctx context.Context, slug, companyName string, data []byte, dataVersion int) (id, slugOut string, err error) {
	profileCount := 0
	if len(data) > 0 {
		var profiles []Profile
		if json.Unmarshal(data, &profiles) == nil {
			profileCount = len(profiles)
		}
	}
	b := make([]byte, 16)
	if _, _ = rand.Read(b); true {}
	idNew := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
	_, err = db.ExecContext(ctx,
		`INSERT INTO talent_maps (id, slug, company_name, data, profile_count, data_version) VALUES (?, ?, ?, ?, ?, ?)
		 ON DUPLICATE KEY UPDATE company_name = VALUES(company_name), data = VALUES(data), profile_count = VALUES(profile_count), data_version = VALUES(data_version), created_at = CURRENT_TIMESTAMP`,
		idNew, slug, companyName, data, profileCount, dataVersion,
	)
	if err != nil {
		return "", "", err
	}
	var idScan string
	err = db.QueryRowContext(ctx, `SELECT id, slug FROM talent_maps WHERE slug = ?`, slug).Scan(&idScan, &slugOut)
	if err != nil {
		return "", "", err
	}
	return idScan, slugOut, nil
}

func slugify(s string) string {
	return strings.Trim(slugRe.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

func uniqueSlug(ctx context.Context, base string) string {
	slug := base
	for i := 0; i < 100; i++ {
		var exists int
		var err error
		if dbDriver == "mysql" {
			err = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM talent_maps WHERE slug = ?)`, slug).Scan(&exists)
		} else {
			var b bool
			err = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM talent_maps WHERE slug = $1)`, slug).Scan(&b)
			exists = 0
			if b {
				exists = 1
			}
		}
		if err != nil || exists == 0 {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", base, i+1)
	}
	return base + "-" + fmt.Sprintf("%d", time.Now().UnixNano()%10000)
}

func GetMapBySlug(ctx context.Context, slug string) (*TalentMap, error) {
	if err := EnsureDB(ctx); err != nil {
		return nil, err
	}
	if !HasDB() {
		return nil, fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, fmt.Errorf("slug required")
	}
	var id, companyName string
	var data []byte
	var dataVersion int
	var createdAt time.Time
	var err error
	if dbDriver == "mysql" {
		err = db.QueryRowContext(ctx, `SELECT id, slug, company_name, data, COALESCE(data_version, 1), created_at FROM talent_maps WHERE slug = ?`, slug).Scan(&id, &slug, &companyName, &data, &dataVersion, &createdAt)
	} else {
		err = db.QueryRowContext(ctx, `SELECT id::text, slug, company_name, data, COALESCE(data_version, 1), created_at FROM talent_maps WHERE slug = $1`, slug).Scan(&id, &slug, &companyName, &data, &dataVersion, &createdAt)
	}
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var profiles []Profile
	if len(data) > 0 {
		if err := json.Unmarshal(data, &profiles); err != nil {
			return nil, err
		}
	}
	return &TalentMap{
		ID:          id,
		Slug:        slug,
		CompanyName: companyName,
		Profiles:    profiles,
		DataVersion: dataVersion,
		CreatedAt:   createdAt,
	}, nil
}

// GetMapProfileCount returns the number of profiles for a map by slug without loading full data (for resume).
func GetMapProfileCount(ctx context.Context, slug string) (int, error) {
	if err := EnsureDB(ctx); err != nil {
		return 0, err
	}
	if !HasDB() {
		return 0, fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return 0, fmt.Errorf("slug required")
	}
	if dbDriver == "mysql" {
		var n int
		err := db.QueryRowContext(ctx, `SELECT COALESCE(profile_count, 0) FROM talent_maps WHERE slug = ?`, slug).Scan(&n)
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return n, err
	}
	var n int
	err := db.QueryRowContext(ctx, `SELECT jsonb_array_length(data) FROM talent_maps WHERE slug = $1`, slug).Scan(&n)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return n, nil
}

// AppendProfilesToMap appends profiles to an existing map by slug. Creates map with "Enrichment in progress" if not exists.
func AppendProfilesToMap(ctx context.Context, slug string, profiles []Profile) error {
	if err := EnsureDB(ctx); err != nil {
		return err
	}
	if !HasDB() {
		return fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return fmt.Errorf("slug required")
	}
	if len(profiles) == 0 {
		return nil
	}
	m, err := GetMapBySlug(ctx, slug)
	if err != nil {
		return err
	}
	var existing []Profile
	companyName := "Enrichment in progress"
	if m != nil {
		existing = m.Profiles
		companyName = m.CompanyName
	}
	merged := append(existing, profiles...)
	dataVer := 1
	if m != nil && m.DataVersion >= 2 {
		dataVer = m.DataVersion
	} else {
		dataVer = 2
	}
	_, _, err = SaveMap(ctx, companyName, slug, merged, dataVer)
	return err
}

// CompleteMap sets the map's company_name to the given value (e.g. "Enriched from LinkedIn") without changing profiles.
// If the map already has a real title (not "Enrichment in progress" or empty), we keep it so the list dropdown shows e.g. "Wayve Talent Map" instead of "Enriched from LinkedIn".
func CompleteMap(ctx context.Context, slug, companyName string) error {
	if err := EnsureDB(ctx); err != nil {
		return err
	}
	if !HasDB() {
		return fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return fmt.Errorf("slug required")
	}
	companyName = strings.TrimSpace(companyName)
	if companyName == "" {
		companyName = "Enriched from LinkedIn"
	}
	if dbDriver == "mysql" {
		_, err := db.ExecContext(ctx, `UPDATE talent_maps SET company_name = CASE WHEN company_name = '' OR company_name = 'Enrichment in progress' THEN ? ELSE company_name END WHERE slug = ?`, companyName, slug)
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE talent_maps SET company_name = CASE WHEN company_name = '' OR company_name = 'Enrichment in progress' THEN $1 ELSE company_name END WHERE slug = $2`, companyName, slug)
	return err
}

// StartEnrichment sets the map's company_name to "Enrichment in progress" so the UI does not show "complete" until /complete is called.
func StartEnrichment(ctx context.Context, slug string) error {
	return CompleteMap(ctx, slug, "Enrichment in progress")
}

// UpdateMapCompanyName sets the map's company_name (e.g. so the list dropdown shows "Wayve Talent Map").
func UpdateMapCompanyName(ctx context.Context, slug, companyName string) error {
	if err := EnsureDB(ctx); err != nil {
		return err
	}
	if !HasDB() {
		return fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return fmt.Errorf("slug required")
	}
	companyName = strings.TrimSpace(companyName)
	if dbDriver == "mysql" {
		_, err := db.ExecContext(ctx, `UPDATE talent_maps SET company_name = ? WHERE slug = ?`, companyName, slug)
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE talent_maps SET company_name = $1 WHERE slug = $2`, companyName, slug)
	return err
}

// SetMapInList sets whether a map appears in the landing-page "saved maps" dropdown (only completed enrichments / explicitly added).
func SetMapInList(ctx context.Context, slug string, inList bool) error {
	if err := EnsureDB(ctx); err != nil {
		return err
	}
	if !HasDB() {
		return fmt.Errorf("database not configured")
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return fmt.Errorf("slug required")
	}
	if dbDriver == "mysql" {
		_, err := db.ExecContext(ctx, `UPDATE talent_maps SET in_talent_map_list = ? WHERE slug = ?`, inList, slug)
		return err
	}
	_, err := db.ExecContext(ctx, `UPDATE talent_maps SET in_talent_map_list = $1 WHERE slug = $2`, inList, slug)
	return err
}

// MapSummary is a lightweight row for listing saved maps (for debugging / verifying storage).
type MapSummary struct {
	Slug         string    `json:"slug"`
	CompanyName  string    `json:"company_name"`
	ProfileCount int       `json:"profile_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// ListMaps returns all saved maps with profile counts. Uses profile_count column to avoid loading large JSON (prevents MySQL "out of sort memory").
func ListMaps(ctx context.Context) ([]MapSummary, error) {
	if err := EnsureDB(ctx); err != nil {
		return nil, err
	}
	if !HasDB() {
		return nil, fmt.Errorf("database not configured")
	}
	var rows *sql.Rows
	var err error
	if dbDriver == "mysql" {
		rows, err = db.QueryContext(ctx, `SELECT slug, company_name, COALESCE(profile_count, 0), created_at FROM talent_maps WHERE in_talent_map_list = 1 ORDER BY created_at DESC LIMIT 100`)
	} else {
		rows, err = db.QueryContext(ctx, `SELECT slug, company_name, COALESCE(profile_count, 0), created_at FROM talent_maps WHERE in_talent_map_list = true ORDER BY created_at DESC LIMIT 100`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MapSummary
	for rows.Next() {
		var slug, companyName string
		var createdAt time.Time
		if dbDriver == "mysql" {
			var n int
			if err := rows.Scan(&slug, &companyName, &n, &createdAt); err != nil {
				return nil, err
			}
			out = append(out, MapSummary{Slug: slug, CompanyName: companyName, ProfileCount: n, CreatedAt: createdAt})
		} else {
			var n int
			if err := rows.Scan(&slug, &companyName, &n, &createdAt); err != nil {
				return nil, err
			}
			out = append(out, MapSummary{Slug: slug, CompanyName: companyName, ProfileCount: n, CreatedAt: createdAt})
		}
	}
	return out, rows.Err()
}
