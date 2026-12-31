package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Membership tiers. A member starts as registered and becomes bespoke only
// when staff confirm an order.
const (
	TierRegistered = "registered"
	TierBespoke    = "bespoke"
)

var (
	// ErrEmailTaken is returned when an email already belongs to a member.
	ErrEmailTaken = errors.New("email already registered")
	// ErrTaken is returned when a unique slot or key is already in use.
	ErrTaken = errors.New("already taken")
	// ErrSlotTaken is returned when a venue slot is already booked.
	ErrSlotTaken = errors.New("slot already booked")
	// ErrNotFound is returned when a row does not exist.
	ErrNotFound = errors.New("not found")
)

// Member is one registered account.
type Member struct {
	ID          string
	MemberNo    string
	Email       string
	DisplayName string
	Tier        string
	Profile     string // JSON, shaped by the API layer
	ContactJSON string // JSON calibration contact, owner only
	RequestJSON string // JSON v18.4 calibration booking request, owner only
	CreatedAt   time.Time
	UpgradedAt  *time.Time
}

// Challenge is one emailed verification code.
type Challenge struct {
	ID        string
	Email     string
	Purpose   string // register | login
	CodeHash  string
	Attempts  int
	ExpiresAt time.Time
	CreatedAt time.Time
	Consumed  bool
}

// Session is one signed-in browser.
type Session struct {
	TokenHash string
	MemberID  string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Order is a commission for one Cocoon with Life Capsule.
type Order struct {
	ID              string
	MemberID        string
	Canopy          int
	UnitCNY         int64
	TotalCNY        int64
	DepositCNY      int64
	BalanceCNY      int64
	PriceVersion    string
	Status          string // placed | confirmed | cancelled
	CreatedAt       time.Time
	ConfirmedAt     *time.Time
	TransferNoticed *time.Time
}

// Deposit is one bank-transfer deposit invoice for an order. The deposit is
// 10% of the total and counts towards it; balance is the remainder.
type Deposit struct {
	Invoice    string
	OrderID    string
	MemberID   string
	DepositCNY int64
	BalanceCNY int64
	Status     string // pending | paid | cancelled
	Purpose    string
	CreatedAt  time.Time
	PaidAt     *time.Time
	VerifiedBy string
	Ref        string
}

// Calibration is the Neural Map Calibration service record created once the
// deposit has been verified. Preferences are optional and never block contact.
type Calibration struct {
	ID           string
	MemberID     string
	OrderID      string
	Status       string // awaitingContact | scheduled | confirmed | cancelled
	Place        string // preferred hospital id, empty when undecided
	Month        string // YYYY-MM or "any"
	Version      int
	Followup     string // pending | assigned | done
	FollowupNote string
	CreatedAt    string
	UpdatedAt    string
}

// Commission is a request for a private meeting; it never changes benefits.
type Commission struct {
	ID          string
	MemberID    string
	Canopy      int
	Name        string
	City        string
	ContactMode string
	Contact     string
	TimeSlot    string
	CreatedAt   time.Time
}

// Reservation is one booked Life Capsule session.
type Reservation struct {
	ID          string
	MemberID    string
	Destination string
	Date        string // local date at the venue
	Slot        string // local start time
	Status      string // active | cancelled
	CreatedAt   time.Time
}

// Invitation is a private invitation between two bespoke members.
type Invitation struct {
	ID        string
	FromID    string
	ToID      string
	Reason    int
	Message   string
	Status    string // sent | withdrawn
	CreatedAt time.Time
}

// Entry is one news item or paper of the members' journal.
type Entry struct {
	ID         string
	Kind       string // news | paper
	Source     string // JSON {zh,en}
	SourceNote string // JSON {zh,en}, may be empty
	Title      string // JSON {zh,en}
	Blurb      string // JSON {zh,en}
	URL        string
	DOI        string
	PartnerKey string // links a news item to a partner, may be empty
}

// Destination is one Life Capsule venue.
type Destination struct {
	ID      string
	Name    string // JSON {zh,en}
	Venue   string // JSON {zh,en}
	Lng     float64
	Lat     float64
	TZ      string
	TZLabel string // JSON {zh,en}
	Slots   string // JSON list of local start times
}

// Event is one private members' event.
type Event struct {
	ID     string
	Name   string // JSON {zh,en}
	Detail string // JSON {zh,en}
	At     string // JSON {zh,en}
}

const memberSchema = `
CREATE TABLE IF NOT EXISTS members (
	id           TEXT PRIMARY KEY,
	member_no    TEXT NOT NULL UNIQUE,
	email        TEXT NOT NULL DEFAULT '' COLLATE NOCASE,
	display_name TEXT NOT NULL,
	tier         TEXT NOT NULL DEFAULT 'registered'
	             CHECK (tier IN ('registered', 'bespoke')),
	profile      TEXT NOT NULL DEFAULT '{}',
	created_at   TEXT NOT NULL,
	upgraded_at  TEXT,
	calibration_contact TEXT NOT NULL DEFAULT '',
	booking_request TEXT NOT NULL DEFAULT '{}'
);
CREATE UNIQUE INDEX IF NOT EXISTS members_email_unique ON members (email) WHERE email <> '';
CREATE TABLE IF NOT EXISTS challenges (
	id          TEXT PRIMARY KEY,
	email       TEXT NOT NULL,
	purpose     TEXT NOT NULL,
	code_hash   TEXT NOT NULL,
	attempts    INTEGER NOT NULL DEFAULT 0,
	expires_at  TEXT NOT NULL,
	consumed_at TEXT,
	created_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS challenges_email ON challenges (email, created_at);
CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	member_id  TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
	created_at TEXT NOT NULL,
	expires_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS orders (
	id              TEXT PRIMARY KEY,
	member_id       TEXT NOT NULL REFERENCES members (id),
	canopy          INTEGER NOT NULL,
	unit_cny        INTEGER NOT NULL,
	total_cny       INTEGER NOT NULL,
	deposit_cny     INTEGER NOT NULL DEFAULT 500000,
	balance_cny     INTEGER NOT NULL DEFAULT 4500000,
	price_version   TEXT NOT NULL DEFAULT 'v11',
	status          TEXT NOT NULL DEFAULT 'placed'
	                CHECK (status IN ('placed', 'confirmed', 'cancelled')),
	idempotency_key TEXT NOT NULL,
	created_at      TEXT NOT NULL,
	confirmed_at    TEXT,
	transfer_noticed_at TEXT,
	UNIQUE (member_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS orders_member ON orders (member_id, created_at);
CREATE TABLE IF NOT EXISTS commissions (
	id           TEXT PRIMARY KEY,
	member_id    TEXT NOT NULL REFERENCES members (id),
	canopy       INTEGER NOT NULL,
	name         TEXT NOT NULL,
	city         TEXT NOT NULL,
	contact_mode TEXT NOT NULL,
	contact      TEXT NOT NULL DEFAULT '',
	time_slot    TEXT NOT NULL,
	created_at   TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reservations (
	id          TEXT PRIMARY KEY,
	member_id   TEXT NOT NULL REFERENCES members (id),
	destination TEXT NOT NULL,
	date        TEXT NOT NULL,
	slot        TEXT NOT NULL,
	status      TEXT NOT NULL DEFAULT 'active'
	            CHECK (status IN ('active', 'cancelled')),
	created_at  TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS reservations_slot
	ON reservations (destination, date, slot) WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS reservations_member
	ON reservations (member_id) WHERE status = 'active';
CREATE TABLE IF NOT EXISTS invitations (
	id         TEXT PRIMARY KEY,
	from_id    TEXT NOT NULL REFERENCES members (id),
	to_id      TEXT NOT NULL REFERENCES members (id),
	reason     INTEGER NOT NULL,
	message    TEXT NOT NULL DEFAULT '',
	status     TEXT NOT NULL DEFAULT 'sent'
	           CHECK (status IN ('sent', 'withdrawn')),
	created_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS invitations_pair
	ON invitations (from_id, to_id) WHERE status = 'sent';
CREATE TABLE IF NOT EXISTS rsvps (
	member_id TEXT NOT NULL REFERENCES members (id),
	event_id  TEXT NOT NULL,
	PRIMARY KEY (member_id, event_id)
);
CREATE TABLE IF NOT EXISTS journal (
	id          TEXT PRIMARY KEY,
	kind        TEXT NOT NULL,
	source      TEXT NOT NULL,
	source_note TEXT NOT NULL DEFAULT '',
	title       TEXT NOT NULL,
	blurb       TEXT NOT NULL,
	url         TEXT NOT NULL,
	doi         TEXT NOT NULL DEFAULT '',
	partner_key TEXT NOT NULL DEFAULT '',
	position    INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS destinations (
	id       TEXT PRIMARY KEY,
	name     TEXT NOT NULL,
	venue    TEXT NOT NULL,
	lng      REAL NOT NULL,
	lat      REAL NOT NULL,
	tz       TEXT NOT NULL,
	tz_label TEXT NOT NULL,
	slots    TEXT NOT NULL,
	position INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS events (
	id       TEXT PRIMARY KEY,
	name     TEXT NOT NULL,
	detail   TEXT NOT NULL,
	at       TEXT NOT NULL,
	position INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_events (
	id     TEXT PRIMARY KEY,
	at     TEXT NOT NULL,
	actor  TEXT NOT NULL,
	action TEXT NOT NULL,
	target TEXT NOT NULL,
	detail TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS audit_at ON audit_events (at);
CREATE TABLE IF NOT EXISTS baseline_records (
	id         TEXT PRIMARY KEY,
	member_id  TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
	system     INTEGER NOT NULL,
	kind       TEXT NOT NULL CHECK (kind IN ('number', 'text', 'signal')),
	item       TEXT NOT NULL,
	agency     TEXT NOT NULL,
	date       TEXT NOT NULL,
	time       TEXT NOT NULL DEFAULT '',
	method     TEXT NOT NULL,
	site       TEXT NOT NULL DEFAULT '',
	value      TEXT NOT NULL DEFAULT '',
	unit       TEXT NOT NULL DEFAULT '',
	range_text TEXT NOT NULL DEFAULT '',
	rate       TEXT NOT NULL DEFAULT '',
	channels   TEXT NOT NULL DEFAULT '',
	duration   TEXT NOT NULL DEFAULT '',
	instrument TEXT NOT NULL DEFAULT '',
	reference  TEXT NOT NULL DEFAULT '',
	band       TEXT NOT NULL DEFAULT '',
	ref        TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS baseline_member ON baseline_records (member_id, system, created_at);
CREATE TABLE IF NOT EXISTS deposits (
	invoice      TEXT PRIMARY KEY,
	order_id     TEXT NOT NULL UNIQUE REFERENCES orders (id),
	member_id    TEXT NOT NULL REFERENCES members (id),
	deposit_cny  INTEGER NOT NULL,
	balance_cny  INTEGER NOT NULL,
	status       TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'cancelled')),
	purpose      TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	paid_at      TEXT,
	verified_by  TEXT NOT NULL DEFAULT '',
	ref          TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS calibrations (
	id            TEXT PRIMARY KEY,
	member_id     TEXT NOT NULL UNIQUE REFERENCES members (id) ON DELETE CASCADE,
	order_id      TEXT NOT NULL DEFAULT '',
	status        TEXT NOT NULL DEFAULT 'awaitingContact',
	place         TEXT NOT NULL DEFAULT '',
	month         TEXT NOT NULL DEFAULT 'any',
	version       INTEGER NOT NULL DEFAULT 1,
	followup      TEXT NOT NULL DEFAULT 'pending' CHECK (followup IN ('pending', 'assigned', 'done')),
	followup_note TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS deposits_member ON deposits (member_id, created_at);
CREATE TABLE IF NOT EXISTS auth_identities (
	id           TEXT PRIMARY KEY,
	member_id    TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
	provider     TEXT NOT NULL CHECK (provider IN ('google', 'passkey')),
	subject      TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	UNIQUE (provider, subject)
);
CREATE INDEX IF NOT EXISTS auth_identities_member ON auth_identities (member_id);
CREATE TABLE IF NOT EXISTS passkey_credentials (
	credential_id BLOB PRIMARY KEY,
	member_id     TEXT NOT NULL REFERENCES members (id) ON DELETE CASCADE,
	public_key    BLOB NOT NULL,
	attestation   BLOB NOT NULL,
	user_handle   BLOB NOT NULL,
	sign_count    INTEGER NOT NULL DEFAULT 0,
	transports    TEXT NOT NULL DEFAULT '[]',
	created_at    TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS auth_flows (
	flow_id      TEXT PRIMARY KEY,
	kind         TEXT NOT NULL,
	state        TEXT NOT NULL DEFAULT '',
	nonce        TEXT NOT NULL DEFAULT '',
	verifier     TEXT NOT NULL DEFAULT '',
	browser_hash TEXT NOT NULL DEFAULT '',
	payload      TEXT NOT NULL DEFAULT '',
	expires_at   TEXT NOT NULL,
	created_at   TEXT NOT NULL,
	consumed_at  TEXT
);
CREATE TABLE IF NOT EXISTS assessments (
	id            TEXT PRIMARY KEY,
	member_id     TEXT NOT NULL UNIQUE REFERENCES members (id) ON DELETE CASCADE,
	areas         TEXT NOT NULL,
	city          TEXT NOT NULL,
	provider_type INTEGER NOT NULL,
	place         TEXT NOT NULL DEFAULT '',
	date          TEXT NOT NULL,
	slot          INTEGER NOT NULL,
	memo          TEXT NOT NULL DEFAULT '',
	updated_at    TEXT NOT NULL
);`

func migrateMembers(db *sql.DB) error {
	if _, err := db.Exec(memberSchema); err != nil {
		return fmt.Errorf("migrate members: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE members ADD COLUMN calibration_contact TEXT NOT NULL DEFAULT ''`); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("migrate members contact: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE members ADD COLUMN booking_request TEXT NOT NULL DEFAULT '{}'`); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("migrate members booking request: %w", err)
	}
	// Older databases declared email UNIQUE, which allows only one empty email.
	// Rebuild the members table once so contact-only accounts can coexist.
	if rebuild, err := membersNeedRebuild(db); err != nil {
		return err
	} else if rebuild {
		if err := rebuildMembersTable(db); err != nil {
			return err
		}
	}
	// Columns added for the v11 deposit model on existing order tables.
	for _, col := range []string{
		`deposit_cny INTEGER NOT NULL DEFAULT 500000`,
		`balance_cny INTEGER NOT NULL DEFAULT 4500000`,
		`price_version TEXT NOT NULL DEFAULT 'v11'`,
		`transfer_noticed_at TEXT`,
	} {
		if _, err := db.Exec(`ALTER TABLE orders ADD COLUMN ` + col); err != nil && !strings.Contains(err.Error(), "duplicate column name") {
			return fmt.Errorf("migrate orders: %w", err)
		}
	}
	// Existing bespoke members from the previous edition have no calibration
	// record yet; open one so their visit preferences work after the upgrade.
	rows, err := db.Query(`SELECT m.id FROM members m LEFT JOIN calibrations c ON c.member_id = m.id WHERE m.tier = 'bespoke' AND c.id IS NULL`)
	if err != nil {
		return fmt.Errorf("backfill calibrations: %w", err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	for _, memberID := range ids {
		calID, err := NewID()
		if err != nil {
			return err
		}
		orderID := ""
		var existing string
		if err := db.QueryRow(`SELECT id FROM orders WHERE member_id = ? ORDER BY created_at DESC LIMIT 1`, memberID).Scan(&existing); err == nil {
			orderID = existing
		}
		now := stamp(time.Now())
		if _, err := db.Exec(`INSERT OR IGNORE INTO calibrations (id, member_id, order_id, status, place, month, version, followup, created_at, updated_at) VALUES (?, ?, ?, 'awaitingContact', '', 'any', 1, 'pending', ?, ?)`,
			calID, memberID, orderID, now, now); err != nil {
			return fmt.Errorf("backfill calibration: %w", err)
		}
	}
	return nil
}

func membersNeedRebuild(db *sql.DB) (bool, error) {
	// Look for a full (non-partial) UNIQUE index on members.email: the old
	// edition declared email UNIQUE, which would allow only one empty email.
	rows, err := db.Query(`PRAGMA index_list('members')`)
	if err != nil {
		return false, fmt.Errorf("inspect members indexes: %w", err)
	}
	defer rows.Close()
	type idx struct {
		name    string
		unique  int
		partial int
	}
	var indexes []idx
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			return false, fmt.Errorf("inspect members indexes: %w", err)
		}
		if unique == 1 && partial == 0 {
			indexes = append(indexes, idx{name, unique, partial})
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	for _, ix := range indexes {
		cols, err := db.Query(`PRAGMA index_info('` + strings.ReplaceAll(ix.name, "'", "''") + `')`)
		if err != nil {
			return false, err
		}
		var onlyEmail bool
		n := 0
		for cols.Next() {
			var seqno, cid int
			var name string
			if err := cols.Scan(&seqno, &cid, &name); err != nil {
				cols.Close()
				return false, err
			}
			n++
			onlyEmail = n == 1 && strings.EqualFold(name, "email")
		}
		cols.Close()
		if onlyEmail {
			return true, nil
		}
	}
	return false, nil
}

func rebuildMembersTable(db *sql.DB) error {
	// Foreign keys must be switched off outside any transaction before the old
	// table is dropped; the single-connection pool guarantees the pragma and the
	// rebuild run on the same connection.
	if _, err := db.Exec(`PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	defer db.Exec(`PRAGMA foreign_keys=ON`)
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	steps := []string{
		`CREATE TABLE members_new (
			id           TEXT PRIMARY KEY,
			member_no    TEXT NOT NULL UNIQUE,
			email        TEXT NOT NULL DEFAULT '' COLLATE NOCASE,
			display_name TEXT NOT NULL,
			tier         TEXT NOT NULL DEFAULT 'registered'
			             CHECK (tier IN ('registered', 'bespoke')),
			profile      TEXT NOT NULL DEFAULT '{}',
			created_at   TEXT NOT NULL,
			upgraded_at  TEXT,
			calibration_contact TEXT NOT NULL DEFAULT '',
			booking_request TEXT NOT NULL DEFAULT '{}'
		)`,
		`INSERT INTO members_new (id, member_no, email, display_name, tier, profile, created_at, upgraded_at, calibration_contact, booking_request)
		 SELECT id, member_no, email, display_name, tier, profile, created_at, upgraded_at, calibration_contact, booking_request FROM members`,
		`DROP TABLE members`,
		`ALTER TABLE members_new RENAME TO members`,
		`CREATE UNIQUE INDEX IF NOT EXISTS members_email_unique ON members (email) WHERE email <> ''`,
	}
	for _, stmt := range steps {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("rebuild members: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	_, err = db.Exec(`PRAGMA foreign_keys=ON`)
	return err
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func stamp(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseStamp(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// NewMemberNo derives the member number the brand specifies: 32 random bytes,
// SHA-256, the first 16 bytes as 32 upper-case hex characters. It identifies a
// member and is never used as a credential.
func NewMemberNo() (string, error) {
	var seed [32]byte
	if _, err := rand.Read(seed[:]); err != nil {
		return "", err
	}
	sum := sha256.Sum256(seed[:])
	return strings.ToUpper(hex.EncodeToString(sum[:16])), nil
}

// CreateMember adds an account with a unique member number. A collision on the
// number is retried; a collision on the email returns ErrEmailTaken.
func (s *Store) CreateMember(id, email, displayName string) (Member, error) {
	now := time.Now().UTC()
	for attempt := 0; attempt < 5; attempt++ {
		no, err := NewMemberNo()
		if err != nil {
			return Member{}, fmt.Errorf("member number: %w", err)
		}
		_, err = s.db.Exec(
			`INSERT INTO members (id, member_no, email, display_name, tier, profile, created_at, calibration_contact) VALUES (?, ?, ?, ?, ?, '{}', ?, '')`,
			id, no, email, displayName, TierRegistered, stamp(now))
		if err == nil {
			return Member{ID: id, MemberNo: no, Email: email, DisplayName: displayName, Tier: TierRegistered, Profile: "{}", CreatedAt: now}, nil
		}
		if !isUnique(err) {
			return Member{}, fmt.Errorf("insert member: %w", err)
		}
		if email != "" && strings.Contains(err.Error(), "email") {
			return Member{}, ErrEmailTaken
		}
		if email == "" && !strings.Contains(err.Error(), "member_no") {
			return Member{}, fmt.Errorf("insert member: %w", err)
		}
		// Otherwise the random member number collided; retry with a new one.
	}
	return Member{}, errors.New("member number collision limit reached")
}

// MemberByContact finds the account owning a verified contact string (email
// address, phone or other handle). Only contact strings the member supplied at
// registration are stored.
func (s *Store) MemberByContact(contact string) (Member, error) {
	m, err := scanMember(s.db.QueryRow(`SELECT `+memberColumns+` FROM members WHERE email = ?`, contact))
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotFound
	}
	return m, err
}

const memberColumns = `id, member_no, email, display_name, tier, profile, created_at, upgraded_at, calibration_contact, booking_request`

func scanMember(row interface{ Scan(...any) error }) (Member, error) {
	var m Member
	var created string
	var upgraded sql.NullString
	var contact, request string
	if err := row.Scan(&m.ID, &m.MemberNo, &m.Email, &m.DisplayName, &m.Tier, &m.Profile, &created, &upgraded, &contact, &request); err != nil {
		return Member{}, err
	}
	m.CreatedAt = parseStamp(created)
	if upgraded.Valid {
		t := parseStamp(upgraded.String)
		m.UpgradedAt = &t
	}
	m.ContactJSON = contact
	m.RequestJSON = request
	return m, nil
}

// MemberByEmail finds the account owning an email address.
func (s *Store) MemberByEmail(email string) (Member, error) {
	m, err := scanMember(s.db.QueryRow(`SELECT `+memberColumns+` FROM members WHERE email = ?`, email))
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotFound
	}
	return m, err
}

// MemberByID finds an account by its internal identifier.
func (s *Store) MemberByID(id string) (Member, error) {
	m, err := scanMember(s.db.QueryRow(`SELECT `+memberColumns+` FROM members WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotFound
	}
	return m, err
}

// Members lists every account, oldest first.
func (s *Store) Members() ([]Member, error) {
	rows, err := s.db.Query(`SELECT ` + memberColumns + ` FROM members ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// UpdateMemberProfile replaces the JSON profile of an account.
func (s *Store) UpdateMemberProfile(id, profile string) error {
	_, err := s.db.Exec(`UPDATE members SET profile = ? WHERE id = ?`, profile, id)
	return err
}

// SaveCalibrationContact stores the owner's visit contact details as JSON.
func (s *Store) SaveCalibrationContact(id, contact string) error {
	_, err := s.db.Exec(`UPDATE members SET calibration_contact = ? WHERE id = ?`, contact, id)
	return err
}

// SaveBookingRequest stores the owner's v18.4 calibration booking intent.
func (s *Store) SaveBookingRequest(id, request string) error {
	_, err := s.db.Exec(`UPDATE members SET booking_request = ? WHERE id = ?`, request, id)
	return err
}

// InsertChallenge stores a verification code hash.
func (s *Store) InsertChallenge(c Challenge) error {
	_, err := s.db.Exec(
		`INSERT INTO challenges (id, email, purpose, code_hash, attempts, expires_at, created_at) VALUES (?, ?, ?, ?, 0, ?, ?)`,
		c.ID, c.Email, c.Purpose, c.CodeHash, stamp(c.ExpiresAt), stamp(c.CreatedAt))
	if err != nil {
		return fmt.Errorf("insert challenge: %w", err)
	}
	return nil
}

// DeleteChallenge removes a code whose mail could not be sent.
func (s *Store) DeleteChallenge(id string) error {
	_, err := s.db.Exec(`DELETE FROM challenges WHERE id = ?`, id)
	return err
}

// Challenge loads one code record.
func (s *Store) Challenge(id string) (Challenge, error) {
	var c Challenge
	var expires, created string
	var consumed sql.NullString
	err := s.db.QueryRow(
		`SELECT id, email, purpose, code_hash, attempts, expires_at, created_at, consumed_at FROM challenges WHERE id = ?`, id).
		Scan(&c.ID, &c.Email, &c.Purpose, &c.CodeHash, &c.Attempts, &expires, &created, &consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return Challenge{}, ErrNotFound
	}
	if err != nil {
		return Challenge{}, err
	}
	c.ExpiresAt, c.CreatedAt, c.Consumed = parseStamp(expires), parseStamp(created), consumed.Valid
	return c, nil
}

// ChallengeStats reports when the last code for an email was issued and how
// many were issued within the window before now.
func (s *Store) ChallengeStats(email string, window time.Duration) (last time.Time, count int, err error) {
	rows, err := s.db.Query(
		`SELECT created_at FROM challenges WHERE email = ? AND created_at >= ? ORDER BY created_at DESC`,
		email, stamp(time.Now().Add(-window)))
	if err != nil {
		return time.Time{}, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var created string
		if err := rows.Scan(&created); err != nil {
			return time.Time{}, 0, err
		}
		if count == 0 {
			last = parseStamp(created)
		}
		count++
	}
	return last, count, rows.Err()
}

// FailChallenge records a wrong code.
func (s *Store) FailChallenge(id string) error {
	_, err := s.db.Exec(`UPDATE challenges SET attempts = attempts + 1 WHERE id = ?`, id)
	return err
}

// ConsumeChallenge marks a code as used exactly once.
func (s *Store) ConsumeChallenge(id string) (bool, error) {
	res, err := s.db.Exec(`UPDATE challenges SET consumed_at = ? WHERE id = ? AND consumed_at IS NULL`, stamp(time.Now()), id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// CreateSession stores the hash of a session token.
func (s *Store) CreateSession(tokenHash, memberID string, expires time.Time) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (token_hash, member_id, created_at, expires_at) VALUES (?, ?, ?, ?)`,
		tokenHash, memberID, stamp(time.Now()), stamp(expires))
	return err
}

// Session resolves a session token hash.
func (s *Store) Session(tokenHash string) (Session, error) {
	var sess Session
	var created, expires string
	err := s.db.QueryRow(`SELECT token_hash, member_id, created_at, expires_at FROM sessions WHERE token_hash = ?`, tokenHash).
		Scan(&sess.TokenHash, &sess.MemberID, &created, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	if err != nil {
		return Session{}, err
	}
	sess.CreatedAt, sess.ExpiresAt = parseStamp(created), parseStamp(expires)
	if !sess.ExpiresAt.After(time.Now()) {
		_ = s.RevokeSession(tokenHash)
		return Session{}, ErrNotFound
	}
	return sess, nil
}

// RevokeSession deletes one session.
func (s *Store) RevokeSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// AddAudit appends an audit event.
func (s *Store) AddAudit(actor, action, target, detail string) error {
	id, err := NewID()
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO audit_events (id, at, actor, action, target, detail) VALUES (?, ?, ?, ?, ?, ?)`,
		id, stamp(time.Now()), actor, action, target, detail)
	return err
}

// AuditCount counts events of one action.
func (s *Store) AuditCount(action string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM audit_events WHERE action = ?`, action).Scan(&n)
	return n, err
}

// InsertOrder creates an order for a member under an idempotency key and
// returns ErrTaken when the key was already used.
func (s *Store) InsertOrder(o Order, key string) error {
	_, err := s.db.Exec(
		`INSERT INTO orders (id, member_id, canopy, unit_cny, total_cny, deposit_cny, balance_cny, price_version, status, idempotency_key, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'placed', ?, ?)`,
		o.ID, o.MemberID, o.Canopy, o.UnitCNY, o.TotalCNY, o.DepositCNY, o.BalanceCNY, o.PriceVersion, key, stamp(o.CreatedAt))
	if isUnique(err) {
		return ErrTaken
	}
	return err
}

const orderColumns = `id, member_id, canopy, unit_cny, total_cny, deposit_cny, balance_cny, price_version, status, created_at, confirmed_at, transfer_noticed_at`

func scanOrder(row interface{ Scan(...any) error }) (Order, error) {
	var o Order
	var created string
	var confirmed, noticed sql.NullString
	if err := row.Scan(&o.ID, &o.MemberID, &o.Canopy, &o.UnitCNY, &o.TotalCNY, &o.DepositCNY, &o.BalanceCNY, &o.PriceVersion, &o.Status, &created, &confirmed, &noticed); err != nil {
		return Order{}, err
	}
	o.CreatedAt = parseStamp(created)
	if confirmed.Valid {
		t := parseStamp(confirmed.String)
		o.ConfirmedAt = &t
	}
	if noticed.Valid {
		t := parseStamp(noticed.String)
		o.TransferNoticed = &t
	}
	return o, nil
}

// OrderByMemberKey returns the order a member created with an idempotency key.
func (s *Store) OrderByMemberKey(memberID, key string) (Order, error) {
	o, err := scanOrder(s.db.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE member_id = ? AND idempotency_key = ?`, memberID, key))
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return o, err
}

// OrderByID finds an order. An empty memberID skips the ownership filter and
// must only be used on staff routes.
func (s *Store) OrderByID(memberID, id string) (Order, error) {
	q := `SELECT ` + orderColumns + ` FROM orders WHERE id = ?`
	args := []any{id}
	if memberID != "" {
		q += ` AND member_id = ?`
		args = append(args, memberID)
	}
	o, err := scanOrder(s.db.QueryRow(q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return o, err
}

// OrdersByStatus lists orders, newest first. An empty status lists all.
func (s *Store) OrdersByStatus(status string) ([]Order, error) {
	q := `SELECT ` + orderColumns + ` FROM orders`
	var args []any
	if status != "" {
		q += ` WHERE status = ?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC`
	return collectOrders(s.db.Query(q, args...))
}

func collectOrders(rows *sql.Rows, err error) ([]Order, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CancelOrder lets the owner withdraw an order that is still placed.
func (s *Store) CancelOrder(memberID, id string) (bool, error) {
	res, err := s.db.Exec(`UPDATE orders SET status = 'cancelled' WHERE id = ? AND member_id = ? AND status = 'placed'`, id, memberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ErrOrderDecided is returned when an order is no longer awaiting payment and
// therefore cannot be changed.
var ErrOrderDecided = errors.New("order already decided")

// SetOrderCanopy updates the configured canopy of a pending order. It reports
// ErrOrderDecided when the order has already been confirmed or cancelled, so
// callers never act on a stale state after another device or staff action.
func (s *Store) SetOrderCanopy(memberID, id string, canopy int) error {
	res, err := s.db.Exec(`UPDATE orders SET canopy = ? WHERE id = ? AND member_id = ? AND status = 'placed'`, canopy, id, memberID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrOrderDecided
	}
	return nil
}

// MarkTransferNoticed records that the member reports having sent the transfer.
// It does not settle anything: staff must verify the receipt.
func (s *Store) MarkTransferNoticed(memberID, id string) (Order, error) {
	res, err := s.db.Exec(`UPDATE orders SET transfer_noticed_at = COALESCE(transfer_noticed_at, ?) WHERE id = ? AND member_id = ? AND status = 'placed'`, stamp(time.Now()), id, memberID)
	if err != nil {
		return Order{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Order{}, ErrNotFound
	}
	return scanOrder(s.db.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE id = ? AND member_id = ?`, id, memberID))
}

// ConfirmDeposit records a verified bank transfer for an invoice and, in the
// same transaction, marks the deposit paid, confirms the order, upgrades the
// member to bespoke, stores the purchased canopy and creates exactly one
// calibration service record with a pending team follow-up. Repeating it for
// the same invoice is a no-op. Amount mismatches are the caller's duty to
// reject before calling.
func (s *Store) ConfirmDeposit(invoice, verifiedBy, ref string, canopy int) (outcome string, order Order, calibration Calibration, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	defer tx.Rollback()
	var orderID, memberID, dStatus, oStatus, profile string
	err = tx.QueryRow(`SELECT order_id, member_id, status FROM deposits WHERE invoice = ?`, invoice).
		Scan(&orderID, &memberID, &dStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return "missing", Order{}, Calibration{}, nil
	}
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	if dStatus == "paid" {
		o, err := scanOrder(tx.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE id = ?`, orderID))
		if err != nil {
			return "", Order{}, Calibration{}, err
		}
		c, err := scanCalibration(tx.QueryRow(`SELECT `+calibrationColumns+` FROM calibrations WHERE member_id = ?`, memberID))
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", Order{}, Calibration{}, err
		}
		return "already_paid", o, c, nil
	}
	if dStatus != "pending" {
		return "cancelled", Order{}, Calibration{}, nil
	}
	if err = tx.QueryRow(`SELECT status, canopy FROM orders WHERE id = ?`, orderID).Scan(&oStatus, &canopy); err != nil {
		return "", Order{}, Calibration{}, err
	}
	if oStatus == "cancelled" {
		return "cancelled", Order{}, Calibration{}, nil
	}
	if err = tx.QueryRow(`SELECT profile FROM members WHERE id = ?`, memberID).Scan(&profile); err != nil {
		return "", Order{}, Calibration{}, err
	}
	now := stamp(time.Now())
	if _, err = tx.Exec(`UPDATE deposits SET status = 'paid', paid_at = ?, verified_by = ?, ref = ? WHERE invoice = ? AND status = 'pending'`, now, verifiedBy, ref, invoice); err != nil {
		return "", Order{}, Calibration{}, err
	}
	if _, err = tx.Exec(`UPDATE orders SET status = 'confirmed', confirmed_at = ? WHERE id = ?`, now, orderID); err != nil {
		return "", Order{}, Calibration{}, err
	}
	// Persist the purchased canopy on the member profile so the self view
	// reports it consistently with the paid order.
	prof := map[string]any{}
	_ = jsonUnmarshal(profile, &prof)
	if prof == nil {
		prof = map[string]any{}
	}
	prof["canopy"] = canopy
	profJSON, err := jsonMarshal(prof)
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	if _, err = tx.Exec(`UPDATE members SET tier = 'bespoke', upgraded_at = ?, profile = ? WHERE id = ?`, now, profJSON, memberID); err != nil {
		return "", Order{}, Calibration{}, err
	}
	calID, err := NewID()
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	if _, err = tx.Exec(`INSERT OR IGNORE INTO calibrations (id, member_id, order_id, status, place, month, version, followup, created_at, updated_at) VALUES (?, ?, ?, 'awaitingContact', '', 'any', 1, 'pending', ?, ?)`,
		calID, memberID, orderID, now, now); err != nil {
		return "", Order{}, Calibration{}, err
	}
	for _, ev := range [][3]string{
		{"deposit.verified", invoice, memberID},
		{"calibration.opened", calID, ref},
	} {
		auditID, err := NewID()
		if err != nil {
			return "", Order{}, Calibration{}, err
		}
		if _, err = tx.Exec(`INSERT INTO audit_events (id, at, actor, action, target, detail) VALUES (?, ?, 'staff', ?, ?, ?)`,
			auditID, now, ev[0], ev[1], ev[2]); err != nil {
			return "", Order{}, Calibration{}, err
		}
	}
	o, err := scanOrder(tx.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE id = ?`, orderID))
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	c, err := scanCalibration(tx.QueryRow(`SELECT `+calibrationColumns+` FROM calibrations WHERE member_id = ?`, memberID))
	if err != nil {
		return "", Order{}, Calibration{}, err
	}
	if err = tx.Commit(); err != nil {
		return "", Order{}, Calibration{}, err
	}
	return "paid", o, c, nil
}

// ConfirmOrder settles the pending deposit invoice of an order. It is kept for
// staff tools that confirm by order id.
func (s *Store) ConfirmOrder(orderID string) (string, error) {
	var invoice string
	err := s.db.QueryRow(`SELECT invoice FROM deposits WHERE order_id = ? ORDER BY created_at DESC LIMIT 1`, orderID).Scan(&invoice)
	if errors.Is(err, sql.ErrNoRows) {
		return "missing", nil
	}
	if err != nil {
		return "", err
	}
	outcome, _, _, err := s.ConfirmDeposit(invoice, "staff", "staff-confirm", -1)
	if outcome == "already_paid" || outcome == "paid" {
		return "confirmed", nil
	}
	return outcome, err
}

// InsertDeposit stores one pending invoice for an order.
func (s *Store) InsertDeposit(d Deposit) error {
	_, err := s.db.Exec(`INSERT INTO deposits (invoice, order_id, member_id, deposit_cny, balance_cny, status, purpose, created_at) VALUES (?, ?, ?, ?, ?, 'pending', ?, ?)`,
		d.Invoice, d.OrderID, d.MemberID, d.DepositCNY, d.BalanceCNY, d.Purpose, stamp(d.CreatedAt))
	if isUnique(err) {
		return ErrTaken
	}
	return err
}

const depositColumns = `invoice, order_id, member_id, deposit_cny, balance_cny, status, purpose, created_at, paid_at, verified_by, ref`

func scanDeposit(row interface{ Scan(...any) error }) (Deposit, error) {
	var d Deposit
	var created string
	var paid sql.NullString
	if err := row.Scan(&d.Invoice, &d.OrderID, &d.MemberID, &d.DepositCNY, &d.BalanceCNY, &d.Status, &d.Purpose, &created, &paid, &d.VerifiedBy, &d.Ref); err != nil {
		return Deposit{}, err
	}
	d.CreatedAt = parseStamp(created)
	if paid.Valid {
		t := parseStamp(paid.String)
		d.PaidAt = &t
	}
	return d, nil
}

// DepositByOrder returns the latest invoice of an order.
func (s *Store) DepositByOrder(memberID, orderID string) (Deposit, error) {
	d, err := scanDeposit(s.db.QueryRow(`SELECT `+depositColumns+` FROM deposits WHERE order_id = ? AND member_id = ? ORDER BY created_at DESC LIMIT 1`, orderID, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return Deposit{}, ErrNotFound
	}
	return d, err
}

// DepositByInvoice returns one invoice.
func (s *Store) DepositByInvoice(invoice string) (Deposit, error) {
	d, err := scanDeposit(s.db.QueryRow(`SELECT `+depositColumns+` FROM deposits WHERE invoice = ?`, invoice))
	if errors.Is(err, sql.ErrNoRows) {
		return Deposit{}, ErrNotFound
	}
	return d, err
}

// Deposits lists invoices, newest first, optionally filtered by status.
func (s *Store) Deposits(status string) ([]Deposit, error) {
	q := `SELECT ` + depositColumns + ` FROM deposits`
	var args []any
	if status != "" {
		q += ` WHERE status = ?`
		args = append(args, status)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Deposit
	for rows.Next() {
		d, err := scanDeposit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

const calibrationColumns = `id, member_id, order_id, status, place, month, version, followup, followup_note, created_at, updated_at`

func scanCalibration(row interface{ Scan(...any) error }) (Calibration, error) {
	var c Calibration
	if err := row.Scan(&c.ID, &c.MemberID, &c.OrderID, &c.Status, &c.Place, &c.Month, &c.Version, &c.Followup, &c.FollowupNote, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Calibration{}, ErrNotFound
		}
		return Calibration{}, err
	}
	return c, nil
}

// CalibrationByMember returns a member's calibration record.
func (s *Store) CalibrationByMember(memberID string) (Calibration, error) {
	return scanCalibration(s.db.QueryRow(`SELECT `+calibrationColumns+` FROM calibrations WHERE member_id = ?`, memberID))
}

// CalibrationByID returns a calibration record owned by the member.
func (s *Store) CalibrationByID(memberID, id string) (Calibration, error) {
	return scanCalibration(s.db.QueryRow(`SELECT `+calibrationColumns+` FROM calibrations WHERE id = ? AND member_id = ?`, id, memberID))
}

// Calibrations lists every calibration record, newest first, for staff.
func (s *Store) Calibrations() ([]Calibration, error) {
	rows, err := s.db.Query(`SELECT ` + calibrationColumns + ` FROM calibrations ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Calibration
	for rows.Next() {
		c, err := scanCalibration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateCalibrationPreferences stores optional hospital and month preferences.
// expectedVersion guards against lost updates. Clearing preferences only
// touches place and month: service state, tier and deposit are untouched.
func (s *Store) UpdateCalibrationPreferences(memberID, id, place, month string, expectedVersion int) (Calibration, bool, error) {
	res, err := s.db.Exec(`UPDATE calibrations SET place = ?, month = ?, version = version + 1, updated_at = ? WHERE id = ? AND member_id = ? AND version = ?`,
		place, month, stamp(time.Now()), id, memberID, expectedVersion)
	if err != nil {
		return Calibration{}, false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return Calibration{}, false, err
	}
	c, err := s.CalibrationByID(memberID, id)
	return c, true, err
}

// SetCalibrationFollowup marks the team task assigned or done.
func (s *Store) SetCalibrationFollowup(id, followup, note string) (bool, error) {
	res, err := s.db.Exec(`UPDATE calibrations SET followup = ?, followup_note = ?, updated_at = ? WHERE id = ?`, followup, note, stamp(time.Now()), id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ActiveOrderForMember returns the member's order that still awaits a
// decision, oldest first.
func (s *Store) ActiveOrderForMember(memberID string) (Order, error) {
	o, err := scanOrder(s.db.QueryRow(
		`SELECT `+orderColumns+` FROM orders WHERE member_id = ? AND status = 'placed' ORDER BY created_at LIMIT 1`, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return o, err
}

// LatestOrderForMember returns the newest order of a member.
func (s *Store) LatestOrderForMember(memberID string) (Order, error) {
	o, err := scanOrder(s.db.QueryRow(
		`SELECT `+orderColumns+` FROM orders WHERE member_id = ? ORDER BY created_at DESC LIMIT 1`, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	return o, err
}

// InsertCommission stores a meeting request.
func (s *Store) InsertCommission(c Commission) error {
	_, err := s.db.Exec(
		`INSERT INTO commissions (id, member_id, canopy, name, city, contact_mode, contact, time_slot, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.MemberID, c.Canopy, c.Name, c.City, c.ContactMode, c.Contact, c.TimeSlot, stamp(c.CreatedAt))
	return err
}

// Commissions lists meeting requests, newest first.
func (s *Store) Commissions() ([]Commission, error) {
	rows, err := s.db.Query(`SELECT id, member_id, canopy, name, city, contact_mode, contact, time_slot, created_at FROM commissions ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Commission
	for rows.Next() {
		var c Commission
		var created string
		if err := rows.Scan(&c.ID, &c.MemberID, &c.Canopy, &c.Name, &c.City, &c.ContactMode, &c.Contact, &c.TimeSlot, &created); err != nil {
			return nil, err
		}
		c.CreatedAt = parseStamp(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

const reservationColumns = `id, member_id, destination, date, slot, status, created_at`

func scanReservation(row interface{ Scan(...any) error }) (Reservation, error) {
	var r Reservation
	var created string
	if err := row.Scan(&r.ID, &r.MemberID, &r.Destination, &r.Date, &r.Slot, &r.Status, &created); err != nil {
		return Reservation{}, err
	}
	r.CreatedAt = parseStamp(created)
	return r, nil
}

// InsertReservation books a session. Unique partial indexes reject a slot
// that is taken and a second active booking by the same member.
func (s *Store) InsertReservation(r Reservation) error {
	_, err := s.db.Exec(
		`INSERT INTO reservations (id, member_id, destination, date, slot, status, created_at) VALUES (?, ?, ?, ?, ?, 'active', ?)`,
		r.ID, r.MemberID, r.Destination, r.Date, r.Slot, stamp(r.CreatedAt))
	if !isUnique(err) {
		return err
	}
	var taken int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM reservations WHERE destination = ? AND date = ? AND slot = ? AND status = 'active'`,
		r.Destination, r.Date, r.Slot).Scan(&taken); err != nil {
		return err
	}
	if taken > 0 {
		return ErrSlotTaken
	}
	return ErrTaken
}

// Reservation finds a booking. An empty memberID skips the ownership filter
// and must only be used on staff routes.
func (s *Store) Reservation(memberID, id string) (Reservation, error) {
	q := `SELECT ` + reservationColumns + ` FROM reservations WHERE id = ?`
	args := []any{id}
	if memberID != "" {
		q += ` AND member_id = ?`
		args = append(args, memberID)
	}
	r, err := scanReservation(s.db.QueryRow(q, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return Reservation{}, ErrNotFound
	}
	return r, err
}

// ActiveReservation returns the member's current booking.
func (s *Store) ActiveReservation(memberID string) (Reservation, error) {
	r, err := scanReservation(s.db.QueryRow(
		`SELECT `+reservationColumns+` FROM reservations WHERE member_id = ? AND status = 'active'`, memberID))
	if errors.Is(err, sql.ErrNoRows) {
		return Reservation{}, ErrNotFound
	}
	return r, err
}

// MoveReservation reschedules a member's active booking. The old row is
// cancelled and a new one inserted in one transaction; ErrTaken means the
// new slot is booked and nothing changed.
func (s *Store) MoveReservation(memberID, id, date, slot string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var destination string
	err = tx.QueryRow(`SELECT destination FROM reservations WHERE id = ? AND member_id = ? AND status = 'active'`, id, memberID).Scan(&destination)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	newID, err := NewID()
	if err != nil {
		return err
	}
	// Cancel first so the member's own slot frees up for the new booking.
	if _, err = tx.Exec(`UPDATE reservations SET status = 'cancelled' WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(
		`INSERT INTO reservations (id, member_id, destination, date, slot, status, created_at) VALUES (?, ?, ?, ?, ?, 'active', ?)`,
		newID, memberID, destination, date, slot, stamp(time.Now())); err != nil {
		if isUnique(err) {
			return ErrTaken
		}
		return err
	}
	return tx.Commit()
}

// CancelReservation releases a member's active booking.
func (s *Store) CancelReservation(memberID, id string) (bool, error) {
	res, err := s.db.Exec(`UPDATE reservations SET status = 'cancelled' WHERE id = ? AND member_id = ? AND status = 'active'`, id, memberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// TakenSlots lists the booked start times of a venue on a local date.
func (s *Store) TakenSlots(destination, date string) ([]string, error) {
	rows, err := s.db.Query(`SELECT slot FROM reservations WHERE destination = ? AND date = ? AND status = 'active'`, destination, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var slot string
		if err := rows.Scan(&slot); err != nil {
			return nil, err
		}
		out = append(out, slot)
	}
	return out, rows.Err()
}

// InsertInvitation records an invitation. One open invitation per pair.
func (s *Store) InsertInvitation(inv Invitation) error {
	_, err := s.db.Exec(
		`INSERT INTO invitations (id, from_id, to_id, reason, message, status, created_at) VALUES (?, ?, ?, ?, ?, 'sent', ?)`,
		inv.ID, inv.FromID, inv.ToID, inv.Reason, inv.Message, stamp(inv.CreatedAt))
	if isUnique(err) {
		return ErrTaken
	}
	return err
}

// InvitationsBy lists the invitations a member sent, newest first.
func (s *Store) InvitationsBy(memberID string) ([]Invitation, error) {
	rows, err := s.db.Query(
		`SELECT id, from_id, to_id, reason, message, status, created_at FROM invitations WHERE from_id = ? ORDER BY created_at DESC`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invitation
	for rows.Next() {
		var inv Invitation
		var created string
		if err := rows.Scan(&inv.ID, &inv.FromID, &inv.ToID, &inv.Reason, &inv.Message, &inv.Status, &created); err != nil {
			return nil, err
		}
		inv.CreatedAt = parseStamp(created)
		out = append(out, inv)
	}
	return out, rows.Err()
}

// WithdrawInvitation closes an invitation sent by a member.
func (s *Store) WithdrawInvitation(memberID, id string) (bool, error) {
	res, err := s.db.Exec(`UPDATE invitations SET status = 'withdrawn' WHERE id = ? AND from_id = ? AND status = 'sent'`, id, memberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// SetRSVP records or clears a member's attendance for an event.
func (s *Store) SetRSVP(memberID, eventID string, attending bool) error {
	if attending {
		_, err := s.db.Exec(`INSERT OR IGNORE INTO rsvps (member_id, event_id) VALUES (?, ?)`, memberID, eventID)
		return err
	}
	_, err := s.db.Exec(`DELETE FROM rsvps WHERE member_id = ? AND event_id = ?`, memberID, eventID)
	return err
}

// RSVPs lists the events a member attends.
func (s *Store) RSVPs(memberID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT event_id FROM rsvps WHERE member_id = ?`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// BaselineRecord is one examination record entered by a member.
type BaselineRecord struct {
	ID, MemberID, Kind, Item, Agency, Date, Time, Method, Site, Value, Unit, RangeText, Rate, Channels, Duration, Instrument, Reference, Band, Ref string
	System                                                                                                                                         int
	CreatedAt, UpdatedAt                                                                                                                           string
}

// Assessment is a member's request for a professional assessment. It is only
// an intent; no provider has confirmed anything.
type Assessment struct {
	ID, MemberID, Areas, City, Place, Date, Memo, UpdatedAt string
	ProviderType, Slot                                      int
}

// BaselineRecords lists a member's examination records, oldest first.
func (s *Store) BaselineRecords(memberID string) ([]BaselineRecord, error) {
	rows, err := s.db.Query(`SELECT id, member_id, system, kind, item, agency, date, time, method, site, value, unit, range_text, rate, channels, duration, instrument, reference, band, ref, created_at, updated_at FROM baseline_records WHERE member_id = ? ORDER BY system, created_at`, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BaselineRecord
	for rows.Next() {
		var r BaselineRecord
		if err := rows.Scan(&r.ID, &r.MemberID, &r.System, &r.Kind, &r.Item, &r.Agency, &r.Date, &r.Time, &r.Method, &r.Site, &r.Value, &r.Unit, &r.RangeText, &r.Rate, &r.Channels, &r.Duration, &r.Instrument, &r.Reference, &r.Band, &r.Ref, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// BaselineRecord returns one record owned by the member.
func (s *Store) BaselineRecord(memberID, id string) (BaselineRecord, error) {
	var r BaselineRecord
	err := s.db.QueryRow(`SELECT id, member_id, system, kind, item, agency, date, time, method, site, value, unit, range_text, rate, channels, duration, instrument, reference, band, ref, created_at, updated_at FROM baseline_records WHERE id = ? AND member_id = ?`, id, memberID).
		Scan(&r.ID, &r.MemberID, &r.System, &r.Kind, &r.Item, &r.Agency, &r.Date, &r.Time, &r.Method, &r.Site, &r.Value, &r.Unit, &r.RangeText, &r.Rate, &r.Channels, &r.Duration, &r.Instrument, &r.Reference, &r.Band, &r.Ref, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return BaselineRecord{}, ErrNotFound
	}
	return r, err
}

func (s *Store) InsertBaselineRecord(r BaselineRecord) error {
	now := stamp(time.Now())
	_, err := s.db.Exec(`INSERT INTO baseline_records (id, member_id, system, kind, item, agency, date, time, method, site, value, unit, range_text, rate, channels, duration, instrument, reference, band, ref, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.MemberID, r.System, r.Kind, r.Item, r.Agency, r.Date, r.Time, r.Method, r.Site, r.Value, r.Unit, r.RangeText, r.Rate, r.Channels, r.Duration, r.Instrument, r.Reference, r.Band, r.Ref, now, now)
	return err
}

func (s *Store) UpdateBaselineRecord(r BaselineRecord) (bool, error) {
	res, err := s.db.Exec(`UPDATE baseline_records SET system = ?, kind = ?, item = ?, agency = ?, date = ?, time = ?, method = ?, site = ?, value = ?, unit = ?, range_text = ?, rate = ?, channels = ?, duration = ?, instrument = ?, reference = ?, band = ?, ref = ?, updated_at = ? WHERE id = ? AND member_id = ?`,
		r.System, r.Kind, r.Item, r.Agency, r.Date, r.Time, r.Method, r.Site, r.Value, r.Unit, r.RangeText, r.Rate, r.Channels, r.Duration, r.Instrument, r.Reference, r.Band, r.Ref, stamp(time.Now()), r.ID, r.MemberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) DeleteBaselineRecord(memberID, id string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM baseline_records WHERE id = ? AND member_id = ?`, id, memberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// Assessment returns a member's assessment request.
func (s *Store) Assessment(memberID string) (Assessment, error) {
	var a Assessment
	err := s.db.QueryRow(`SELECT id, member_id, areas, city, provider_type, place, date, slot, memo, updated_at FROM assessments WHERE member_id = ?`, memberID).
		Scan(&a.ID, &a.MemberID, &a.Areas, &a.City, &a.ProviderType, &a.Place, &a.Date, &a.Slot, &a.Memo, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Assessment{}, ErrNotFound
	}
	return a, err
}

// SaveAssessment creates or replaces the member's assessment request.
func (s *Store) SaveAssessment(a Assessment) error {
	now := stamp(time.Now())
	_, err := s.db.Exec(`INSERT INTO assessments (id, member_id, areas, city, provider_type, place, date, slot, memo, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(member_id) DO UPDATE SET areas = excluded.areas, city = excluded.city, provider_type = excluded.provider_type, place = excluded.place, date = excluded.date, slot = excluded.slot, memo = excluded.memo, updated_at = excluded.updated_at`,
		a.ID, a.MemberID, a.Areas, a.City, a.ProviderType, a.Place, a.Date, a.Slot, a.Memo, now)
	return err
}

func (s *Store) DeleteAssessment(memberID string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM assessments WHERE member_id = ?`, memberID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// SeedContent fills the venue and event tables on first start. Rows are keyed
// by identifier so restarting never duplicates them.
func (s *Store) SeedContent(destinations []Destination, events []Event) error {
	for i, d := range destinations {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO destinations (id, name, venue, lng, lat, tz, tz_label, slots, position) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			d.ID, d.Name, d.Venue, d.Lng, d.Lat, d.TZ, d.TZLabel, d.Slots, i); err != nil {
			return fmt.Errorf("seed destination %s: %w", d.ID, err)
		}
	}
	for i, e := range events {
		if _, err := s.db.Exec(
			`INSERT OR IGNORE INTO events (id, name, detail, at, position) VALUES (?, ?, ?, ?, ?)`,
			e.ID, e.Name, e.Detail, e.At, i); err != nil {
			return fmt.Errorf("seed event %s: %w", e.ID, err)
		}
	}
	return nil
}

// Journal lists the journal in editorial order. A kind of news or paper
// narrows the list.
func (s *Store) Journal(kind string) ([]Entry, error) {
	q := `SELECT id, kind, source, source_note, title, blurb, url, doi, partner_key FROM journal`
	var args []any
	if kind != "" {
		q += ` WHERE kind = ?`
		args = append(args, kind)
	}
	return collectEntries(s.db.Query(q+` ORDER BY position`, args...))
}

// JournalByPartner lists the news items about one partner.
func (s *Store) JournalByPartner(key string) ([]Entry, error) {
	return collectEntries(s.db.Query(
		`SELECT id, kind, source, source_note, title, blurb, url, doi, partner_key FROM journal WHERE partner_key = ? ORDER BY position`, key))
}

func collectEntries(rows *sql.Rows, err error) ([]Entry, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Kind, &e.Source, &e.SourceNote, &e.Title, &e.Blurb, &e.URL, &e.DOI, &e.PartnerKey); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Destinations lists the Life Capsule venues.
func (s *Store) Destinations() ([]Destination, error) {
	rows, err := s.db.Query(`SELECT id, name, venue, lng, lat, tz, tz_label, slots FROM destinations ORDER BY position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Destination
	for rows.Next() {
		var d Destination
		if err := rows.Scan(&d.ID, &d.Name, &d.Venue, &d.Lng, &d.Lat, &d.TZ, &d.TZLabel, &d.Slots); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Destination finds a venue by identifier.
func (s *Store) Destination(id string) (Destination, error) {
	all, err := s.Destinations()
	if err != nil {
		return Destination{}, err
	}
	for _, d := range all {
		if d.ID == id {
			return d, nil
		}
	}
	return Destination{}, ErrNotFound
}

// Events lists the private events.
func (s *Store) Events() ([]Event, error) {
	rows, err := s.db.Query(`SELECT id, name, detail, at FROM events ORDER BY position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Detail, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func jsonMarshal(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func jsonUnmarshal(s string, v any) error {
	return json.Unmarshal([]byte(s), v)
}

// AuthIdentity links an external sign-in method to a member.
type AuthIdentity struct {
	ID        string
	MemberID  string
	Provider  string
	Subject   string
	CreatedAt time.Time
}

// PasskeyCredential is one WebAuthn credential bound to a member.
type PasskeyCredential struct {
	ID          []byte
	MemberID    string
	PublicKey   []byte
	Attestation []byte
	UserHandle  []byte
	SignCount   uint32
	Transports  []string
	CreatedAt   time.Time
}

// AuthFlow is a short-lived, single-use sign-in or registration state.
type AuthFlow struct {
	FlowID      string
	Kind        string
	State       string
	Nonce       string
	Verifier    string
	BrowserHash string
	Payload     string
	ExpiresAt   time.Time
	CreatedAt   time.Time
	ConsumedAt  *time.Time
}

func (s *Store) InsertAuthFlow(f AuthFlow) error {
	_, err := s.db.Exec(`INSERT INTO auth_flows (flow_id, kind, state, nonce, verifier, browser_hash, payload, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.FlowID, f.Kind, f.State, f.Nonce, f.Verifier, f.BrowserHash, f.Payload, stamp(f.ExpiresAt), stamp(f.CreatedAt))
	return err
}

func (s *Store) AuthFlow(flowID, kind string) (AuthFlow, error) {
	var f AuthFlow
	var exp, created string
	var consumed sql.NullString
	err := s.db.QueryRow(`SELECT flow_id, kind, state, nonce, verifier, browser_hash, payload, expires_at, created_at, consumed_at FROM auth_flows WHERE flow_id = ? AND kind = ?`, flowID, kind).
		Scan(&f.FlowID, &f.Kind, &f.State, &f.Nonce, &f.Verifier, &f.BrowserHash, &f.Payload, &exp, &created, &consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthFlow{}, ErrNotFound
	}
	if err != nil {
		return AuthFlow{}, err
	}
	f.ExpiresAt, f.CreatedAt = parseStamp(exp), parseStamp(created)
	if consumed.Valid {
		t := parseStamp(consumed.String)
		f.ConsumedAt = &t
	}
	return f, nil
}

func (s *Store) AuthFlowByState(state string) (AuthFlow, error) {
	var f AuthFlow
	var exp, created string
	var consumed sql.NullString
	err := s.db.QueryRow(`SELECT flow_id, kind, state, nonce, verifier, browser_hash, payload, expires_at, created_at, consumed_at FROM auth_flows WHERE state = ?`, state).
		Scan(&f.FlowID, &f.Kind, &f.State, &f.Nonce, &f.Verifier, &f.BrowserHash, &f.Payload, &exp, &created, &consumed)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthFlow{}, ErrNotFound
	}
	if err != nil {
		return AuthFlow{}, err
	}
	f.ExpiresAt, f.CreatedAt = parseStamp(exp), parseStamp(created)
	if consumed.Valid {
		t := parseStamp(consumed.String)
		f.ConsumedAt = &t
	}
	return f, nil
}

// ConsumeAuthFlow marks a flow used only if it is still unused and unexpired.
func (s *Store) ConsumeAuthFlow(flowID string) (bool, error) {
	res, err := s.db.Exec(`UPDATE auth_flows SET consumed_at = ? WHERE flow_id = ? AND consumed_at IS NULL AND expires_at > ?`,
		stamp(time.Now()), flowID, stamp(time.Now()))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// IdentityByProvider finds the member owning a Google subject or passkey handle.
func (s *Store) IdentityByProvider(provider, subject string) (AuthIdentity, error) {
	var id AuthIdentity
	var created string
	err := s.db.QueryRow(`SELECT id, member_id, provider, subject, created_at FROM auth_identities WHERE provider = ? AND subject = ?`, provider, subject).
		Scan(&id.ID, &id.MemberID, &id.Provider, &id.Subject, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthIdentity{}, ErrNotFound
	}
	if err != nil {
		return AuthIdentity{}, err
	}
	id.CreatedAt = parseStamp(created)
	return id, nil
}

// InsertIdentity atomically creates one sign-in method for a member.
func (s *Store) InsertIdentity(memberID, provider, subject string) (AuthIdentity, error) {
	id, err := NewID()
	if err != nil {
		return AuthIdentity{}, err
	}
	now := time.Now().UTC()
	_, err = s.db.Exec(`INSERT INTO auth_identities (id, member_id, provider, subject, created_at) VALUES (?, ?, ?, ?, ?)`, id, memberID, provider, subject, stamp(now))
	if isUnique(err) {
		return AuthIdentity{}, ErrTaken
	}
	return AuthIdentity{ID: id, MemberID: memberID, Provider: provider, Subject: subject, CreatedAt: now}, err
}

func (s *Store) SavePasskeyCredential(c PasskeyCredential) error {
	_, err := s.db.Exec(`INSERT INTO passkey_credentials (credential_id, member_id, public_key, attestation, user_handle, sign_count, transports, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.MemberID, c.PublicKey, c.Attestation, c.UserHandle, c.SignCount, jsonMarshalSafe(c.Transports), stamp(c.CreatedAt))
	if isUnique(err) {
		return ErrTaken
	}
	return err
}

func (s *Store) UpdatePasskeySignCount(id []byte, count uint32) error {
	_, err := s.db.Exec(`UPDATE passkey_credentials SET sign_count = ? WHERE credential_id = ?`, count, id)
	return err
}

func (s *Store) PasskeyCredentialsByUserHandle(handle []byte) ([]PasskeyCredential, error) {
	rows, err := s.db.Query(`SELECT credential_id, member_id, public_key, attestation, user_handle, sign_count, transports, created_at FROM passkey_credentials WHERE user_handle = ?`, handle)
	if err != nil {
		return nil, err
	}
	return collectPasskeys(rows)
}

func (s *Store) PasskeyCredentialsByMember(memberID string) ([]PasskeyCredential, error) {
	rows, err := s.db.Query(`SELECT credential_id, member_id, public_key, attestation, user_handle, sign_count, transports, created_at FROM passkey_credentials WHERE member_id = ?`, memberID)
	if err != nil {
		return nil, err
	}
	return collectPasskeys(rows)
}

func collectPasskeys(rows *sql.Rows) ([]PasskeyCredential, error) {
	defer rows.Close()
	var out []PasskeyCredential
	for rows.Next() {
		var c PasskeyCredential
		var transports, created string
		if err := rows.Scan(&c.ID, &c.MemberID, &c.PublicKey, &c.Attestation, &c.UserHandle, &c.SignCount, &transports, &created); err != nil {
			return nil, err
		}
		_ = jsonUnmarshal(transports, &c.Transports)
		c.CreatedAt = parseStamp(created)
		out = append(out, c)
	}
	return out, rows.Err()
}

func jsonMarshalSafe(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
