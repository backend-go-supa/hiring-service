package clients

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gocql/gocql"
	"github.com/scylladb/gocqlx/v3"
	"github.com/scylladb/gocqlx/v3/qb"

	"github.com/gosupa/hiring-service/internal/config"
)

// ScyllaDBClient handles ScyllaDB operations
type ScyllaDBClient struct {
	session gocqlx.Session
	logger  *slog.Logger
}

// NewScyllaDBClient creates a new ScyllaDB client with two-phase connection
// Phase 1: Connect without keyspace → create keyspace
// Phase 2: Reconnect with keyspace → initialize schema
func NewScyllaDBClient(cfg config.ScyllaDBConfig, logger *slog.Logger) (*ScyllaDBClient, error) {
	logger.Info("connecting to ScyllaDB",
		"hosts", cfg.Hosts,
		"keyspace", cfg.Keyspace,
		"username", cfg.Username,
	)

	// Phase 1: Connect without keyspace to create it
	cluster := gocql.NewCluster(cfg.Hosts...)
	cluster.Consistency = gocql.LocalQuorum
	cluster.Timeout = cfg.RequestTimeout
	cluster.ConnectTimeout = cfg.ConnectionTimeout
	cluster.RetryPolicy = &gocql.SimpleRetryPolicy{NumRetries: cfg.NumRetries}
	cluster.ReconnectInterval = cfg.ReconnectInterval

	// Set authentication if username and password are provided
	if cfg.Username != "" && cfg.Password != "" {
		cluster.Authenticator = gocql.PasswordAuthenticator{
			Username: cfg.Username,
			Password: cfg.Password,
		}
	}

	// Create session without keyspace
	session, err := cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ScyllaDB: %w", err)
	}

	logger.Info("successfully connected to ScyllaDB")

	// Create keyspace and tables
	client := &ScyllaDBClient{
		session: gocqlx.Session{Session: session},
		logger:  logger,
	}

	if err := client.initSchema(cfg.Keyspace, cfg.ReplicationFactor); err != nil {
		session.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	// Close initial session
	session.Close()

	// Phase 2: Reconnect with keyspace
	cluster.Keyspace = cfg.Keyspace
	session, err = cluster.CreateSession()
	if err != nil {
		return nil, fmt.Errorf("failed to reconnect to ScyllaDB with keyspace: %w", err)
	}

	logger.Info("database schema initialized")

	// Wrap the session with gocqlx
	gocqlxSession, err := gocqlx.WrapSession(session, err)
	if err != nil {
		session.Close()
		return nil, fmt.Errorf("failed to wrap session with gocqlx: %w", err)
	}

	client.session = gocqlxSession

	return client, nil
}

// initSchema creates keyspace and all tables
func (c *ScyllaDBClient) initSchema(keyspace string, replicationFactor int) error {
	// Query datacenter from system.local
	var datacenter string
	if err := c.session.Session.Query("SELECT data_center FROM system.local").Scan(&datacenter); err != nil {
		return fmt.Errorf("failed to query datacenter: %w", err)
	}
	c.logger.Info("detected datacenter", "datacenter", datacenter)

	// Create keyspace with NetworkTopologyStrategy using detected datacenter
	createKeyspace := fmt.Sprintf(`
		CREATE KEYSPACE IF NOT EXISTS %s
		WITH replication = {
			'class': 'NetworkTopologyStrategy',
			'%s': %d
		}
	`, keyspace, datacenter, replicationFactor)

	if err := c.session.Session.Query(createKeyspace).Exec(); err != nil {
		return fmt.Errorf("failed to create keyspace: %w", err)
	}

	// Example table creation - customize for your schema
	tables := []string{
		// Example: User entity table
		fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.your_table (
				id text PRIMARY KEY,
				user_id text,
				created_at timestamp
			)
		`, keyspace),

		// Example: Counter table
		fmt.Sprintf(`
			CREATE TABLE IF NOT EXISTS %s.your_counters (
				entity_id text PRIMARY KEY,
				count bigint,
				updated_at timestamp
			)
		`, keyspace),
	}

	for _, table := range tables {
		if err := c.session.Session.Query(table).Exec(); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

// Close closes the ScyllaDB session
func (c *ScyllaDBClient) Close() {
	if c.session.Session != nil {
		c.session.Session.Close()
		c.logger.Info("ScyllaDB connection closed")
	}
}

// Example CRUD operations below - customize for your use case

// Insert example - idempotent insert
func (c *ScyllaDBClient) InsertEntity(entityID, userID string) error {
	// Check if entity already exists (ScyllaDB Cloud doesn't support LWT with tablets)
	var count int
	selectStmt, selectNames := qb.Select("your_table").
		Columns("COUNT(*)").
		Where(qb.Eq("id")).
		ToCql()

	selectQuery := c.session.Query(selectStmt, selectNames).
		BindStruct(&struct {
			ID string `db:"id"`
		}{ID: entityID}).
		Consistency(gocql.LocalQuorum)

	if err := selectQuery.GetRelease(&count); err != nil && err != gocql.ErrNotFound {
		return fmt.Errorf("failed to check existing entity: %w", err)
	}

	if count > 0 {
		return nil // Already exists, idempotent
	}

	// Insert new entity
	insertStmt, insertNames := qb.Insert("your_table").
		Columns("id", "user_id", "created_at").
		ToCql()

	insertQuery := c.session.Query(insertStmt, insertNames).
		BindStruct(&struct {
			ID        string    `db:"id"`
			UserID    string    `db:"user_id"`
			CreatedAt time.Time `db:"created_at"`
		}{
			ID:        entityID,
			UserID:    userID,
			CreatedAt: time.Now(),
		}).
		Consistency(gocql.LocalQuorum)

	return insertQuery.ExecRelease()
}

// IncrementCounter example - read-modify-write pattern
// Note: ScyllaDB Cloud with tablets doesn't support counter columns or LWT
func (c *ScyllaDBClient) IncrementCounter(entityID string) error {
	// Read current value
	var counter struct {
		EntityID  string    `db:"entity_id"`
		Count     int64     `db:"count"`
		UpdatedAt time.Time `db:"updated_at"`
	}

	selectStmt, selectNames := qb.Select("your_counters").
		Where(qb.Eq("entity_id")).
		ToCql()

	selectQuery := c.session.Query(selectStmt, selectNames).
		BindStruct(&struct {
			EntityID string `db:"entity_id"`
		}{EntityID: entityID}).
		Consistency(gocql.One)

	err := selectQuery.GetRelease(&counter)
	if err != nil && err != gocql.ErrNotFound {
		return fmt.Errorf("failed to get counter: %w", err)
	}

	// Initialize if not found
	if err == gocql.ErrNotFound {
		counter = struct {
			EntityID  string    `db:"entity_id"`
			Count     int64     `db:"count"`
			UpdatedAt time.Time `db:"updated_at"`
		}{
			EntityID: entityID,
			Count:    0,
		}
	}

	// Increment
	counter.Count++
	counter.UpdatedAt = time.Now()

	// Write back
	insertStmt, insertNames := qb.Insert("your_counters").
		Columns("entity_id", "count", "updated_at").
		ToCql()

	insertQuery := c.session.Query(insertStmt, insertNames).
		BindStruct(&counter).
		Consistency(gocql.LocalQuorum)

	return insertQuery.ExecRelease()
}

// GetByID example
func (c *ScyllaDBClient) GetByID(entityID string) (string, error) {
	var result struct {
		ID     string `db:"id"`
		UserID string `db:"user_id"`
	}

	selectStmt, selectNames := qb.Select("your_table").
		Where(qb.Eq("id")).
		ToCql()

	selectQuery := c.session.Query(selectStmt, selectNames).
		BindStruct(&struct {
			ID string `db:"id"`
		}{ID: entityID}).
		Consistency(gocql.One)

	if err := selectQuery.GetRelease(&result); err != nil {
		if err == gocql.ErrNotFound {
			return "", fmt.Errorf("entity not found")
		}
		return "", fmt.Errorf("failed to get entity: %w", err)
	}

	return result.UserID, nil
}

// BatchInsert example
func (c *ScyllaDBClient) BatchInsert(entities []struct {
	ID     string
	UserID string
}) error {
	batch := c.session.Session.NewBatch(gocql.LoggedBatch)
	batch.Cons = gocql.LocalQuorum

	insertStmt, _ := qb.Insert("your_table").
		Columns("id", "user_id", "created_at").
		ToCql()

	for _, entity := range entities {
		batch.Query(insertStmt, qb.M{
			"id":         entity.ID,
			"user_id":    entity.UserID,
			"created_at": time.Now(),
		})
	}

	return c.session.Session.ExecuteBatch(batch)
}
