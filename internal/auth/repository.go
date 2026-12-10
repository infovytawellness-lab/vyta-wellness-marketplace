package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errConflict     = errors.New("account conflict")
	errUnauthorized = errors.New("unauthorized")
	errNotFound     = errors.New("account not found")
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const accountColumns = `a.id::text, a.email, a.username, a.first_name, a.last_name,
	a.address, a.phone_number, a.emirates_id_ciphertext IS NOT NULL, a.role, a.is_blocked`

func (a *Account) scanTargets() []any {
	return []any{&a.ID, &a.Email, &a.Username, &a.FirstName, &a.LastName, &a.Address, &a.PhoneNumber, &a.EmiratesIDOnFile, &a.Role, &a.Blocked}
}

func (a *Account) setProfileStatus() {
	a.ProfileComplete = a.FirstName != "" && a.LastName != "" && a.Address != "" &&
		a.PhoneNumber != "" && a.EmiratesIDOnFile
}

func scanAccount(row pgx.Row) (Account, error) {
	var a Account
	err := row.Scan(a.scanTargets()...)
	a.setProfileStatus()
	return a, err
}

func conflictError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return errConflict
	}
	return err
}

func (r *Repository) register(ctx context.Context, id string, in RegisterInput, password, eid []byte) (Account, error) {
	a, err := scanAccount(r.db.QueryRow(ctx, `INSERT INTO accounts AS a
		(id, email, username, password_hash, first_name, last_name, address, phone_number, emirates_id_ciphertext)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING `+accountColumns,
		id, in.Email, in.Username, password, in.FirstName, in.LastName, in.Address, in.PhoneNumber, eid))
	return a, conflictError(err)
}

func (r *Repository) byLogin(ctx context.Context, login string) (Account, []byte, error) {
	var a Account
	var password []byte
	err := r.db.QueryRow(ctx, `SELECT `+accountColumns+`, a.password_hash
		FROM accounts a WHERE a.username = $1 OR a.email = $1`, login).Scan(append(a.scanTargets(), &password)...)
	a.setProfileStatus()
	return a, password, err
}

func (r *Repository) updateProfile(ctx context.Context, id string, in ProfileInput, eid []byte) (Account, error) {
	return scanAccount(r.db.QueryRow(ctx, `UPDATE accounts AS a
		SET first_name=$2, last_name=$3, address=$4, phone_number=$5, emirates_id_ciphertext=COALESCE($6, a.emirates_id_ciphertext),
			updated_at=now()
		WHERE id=$1 RETURNING `+accountColumns, id, in.FirstName, in.LastName, in.Address, in.PhoneNumber, eid))
}

func (r *Repository) addCredentials(ctx context.Context, id, username string, password []byte) (Account, error) {
	a, err := scanAccount(r.db.QueryRow(ctx, `UPDATE accounts AS a SET username=$2, password_hash=$3, updated_at=now()
		WHERE id=$1 AND a.password_hash IS NULL RETURNING `+accountColumns, id, username, password))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, errConflict
	}
	return a, conflictError(err)
}

func (r *Repository) addSession(ctx context.Context, id string, hash []byte, expires time.Time) error {
	_, err := r.db.Exec(ctx, `INSERT INTO account_sessions (token_hash, account_id, expires_at) VALUES ($1,$2,$3)`, hash, id, expires)
	return err
}

func (r *Repository) bySession(ctx context.Context, hash []byte) (Account, error) {
	a, err := scanAccount(r.db.QueryRow(ctx, `SELECT `+accountColumns+`
		FROM account_sessions s JOIN accounts a ON a.id = s.account_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND NOT a.is_blocked`, hash))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, errUnauthorized
	}
	return a, err
}

func (r *Repository) setRole(ctx context.Context, id, role string) (Account, error) {
	a, err := scanAccount(r.db.QueryRow(ctx, `UPDATE accounts AS a SET role=$2, updated_at=now()
		WHERE id=$1 RETURNING `+accountColumns, id, role))
	if errors.Is(err, pgx.ErrNoRows) {
		return a, errNotFound
	}
	return a, err
}

func (r *Repository) deleteSession(ctx context.Context, hash []byte) error {
	_, err := r.db.Exec(ctx, `DELETE FROM account_sessions WHERE token_hash=$1`, hash)
	return err
}

func (r *Repository) addChallenge(ctx context.Context, nonce, scope []byte, provider string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO account_oauth_challenges (nonce_hash, session_scope, provider, expires_at)
		VALUES ($1,$2,$3,now() + interval '5 minutes')`, nonce, scope, provider)
	return err
}

func (r *Repository) useChallenge(ctx context.Context, nonce, scope []byte, provider string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM account_oauth_challenges
		WHERE nonce_hash=$1 AND session_scope=$2 AND provider=$3 AND expires_at > now()`, nonce, scope, provider)
	if err == nil && tag.RowsAffected() == 0 {
		return errUnauthorized
	}
	return err
}

func (r *Repository) byIdentity(ctx context.Context, provider, subject string) (Account, error) {
	return scanAccount(r.db.QueryRow(ctx, `SELECT `+accountColumns+`
		FROM account_identities i JOIN accounts a ON a.id = i.account_id WHERE i.provider=$1 AND i.subject=$2`, provider, subject))
}

func (r *Repository) registerSocial(ctx context.Context, id, email, provider, subject string) (a Account, err error) {
	err = pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		a, err = scanAccount(tx.QueryRow(ctx, `INSERT INTO accounts AS a (id, email) VALUES ($1,$2) RETURNING `+accountColumns, id, email))
		if err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO account_identities (account_id, provider, subject) VALUES ($1,$2,$3)`, id, provider, subject)
		return err
	})
	return a, conflictError(err)
}

func (r *Repository) link(ctx context.Context, id, provider, subject string) error {
	// Re-linking the same identity is idempotent; neither account nor provider can be silently replaced.
	tag, err := r.db.Exec(ctx, `INSERT INTO account_identities (account_id, provider, subject) VALUES ($1,$2,$3)
		ON CONFLICT (account_id, provider) DO UPDATE SET subject=account_identities.subject
		WHERE account_identities.subject=EXCLUDED.subject`, id, provider, subject)
	if err != nil {
		return conflictError(err)
	}
	if tag.RowsAffected() == 0 {
		return errConflict
	}
	return nil
}
