package transport

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	rpc "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1/edgeatlasv1connect"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/argon2"
)

type identity struct {
	pool    *pgxpool.Pool
	cache   *redis.Client
	now     func() time.Time
	mailKey string
	slots   chan struct{}
}

func MountIdentity(r chi.Router, pool *pgxpool.Pool, cache *redis.Client, key string, log *slog.Logger) {
	s := &identity{pool, cache, time.Now, key, make(chan struct{}, 2)}
	r.Mount(rpc.NewIdentityServiceHandler(s, connect.WithReadMaxBytes(64<<10), connect.WithInterceptors(boundary(log))))
	r.Mount(rpc.NewAdministrationServiceHandler(s, connect.WithReadMaxBytes(4<<20), connect.WithInterceptors(boundary(log))))
}

const cookieName = "__Host-edge"

type session struct {
	ID          pgtype.UUID
	Version     int32
	CSRF        string
	Start, Last int64
}

func random() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func digest(t string) []byte { d := sha256.Sum256([]byte(t)); return d[:] }
func mailToken(key, id string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte("edge-mail-v1/" + id))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
func stamp(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
func password(p, salt string) string {
	return "$argon2id$v=19$m=19456,t=2,p=1$" + salt + "$" + base64.RawStdEncoding.EncodeToString(argon2.IDKey([]byte(p), []byte(salt), 2, 19456, 1, 32))
}
func matches(p, hash string) bool {
	parts := strings.Split(hash, "$")
	salt := "missing"
	if len(parts) == 6 {
		salt = parts[4]
	}
	return hmac.Equal([]byte(password(p, salt)), []byte(hash))
}
func validPassword(p string) bool { return len(p) >= 12 && len(p) <= 256 }
func normalized(raw string) string {
	e := strings.ToLower(strings.TrimSpace(raw))
	a, err := mail.ParseAddress(e)
	if err != nil || a.Address != e || len(e) > 254 {
		return ""
	}
	return e
}
func safe(a db.Account) *v1.SafeUser {
	var p struct{ Theme string }
	_ = json.Unmarshal(a.Preferences, &p)
	return &v1.SafeUser{Id: a.ID.String(), Email: a.Email, Role: a.Role, Verified: a.Verified, Version: uint32(a.AuthVersion), Theme: p.Theme}
}

type result struct {
	user         *v1.SafeUser
	csrf, cookie string
	version      int32
}

func (s *identity) rotate(ctx context.Context, old string, a db.Account, out *result) error {
	now := s.now().Unix()
	st := session{a.ID, a.AuthVersion, random(), now, now}
	raw, _ := json.Marshal(st)
	id := random()
	_, err := s.cache.TxPipelined(ctx, func(p redis.Pipeliner) error {
		if old != "" {
			p.Del(ctx, old)
		}
		p.Set(ctx, "session:"+id, raw, 30*time.Minute)
		return nil
	})
	out.csrf = st.CSRF
	out.cookie = (&http.Cookie{Name: cookieName, Value: id, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}).String()
	return err
}
func (s *identity) load(ctx context.Context, h http.Header) (string, session, error) {
	var st session
	c, err := (&http.Request{Header: h}).Cookie(cookieName)
	if err != nil || len(c.Value) != 43 {
		return "", st, redis.Nil
	}
	k := "session:" + c.Value
	b, err := s.cache.Get(ctx, k).Bytes()
	if err != nil {
		return "", st, err
	}
	if json.Unmarshal(b, &st) != nil || st.CSRF == "" {
		return "", session{}, redis.Nil
	}
	n := s.now().Unix()
	if n-st.Start >= 86400 || n-st.Last >= 1800 {
		return "", session{}, redis.Nil
	}
	st.Last = n
	b, _ = json.Marshal(st)
	ttl := min(1800, 86400-(n-st.Start))
	ok, err := s.cache.SetXX(ctx, k, b, time.Duration(ttl)*time.Second).Result()
	if err != nil {
		return "", session{}, err
	}
	if !ok {
		return "", session{}, redis.Nil
	}
	return k, st, nil
}

// Reserve before hashing so concurrent failures cannot overshoot either window.
var reserve = redis.NewScript(`
for i,key in ipairs(KEYS) do
 if tonumber(redis.call('get',key) or 0)>=tonumber(ARGV[i]) then return 0 end
end
for _,key in ipairs(KEYS) do
 if redis.call('incr',key)==1 then redis.call('expire',key,900) end
end
return 1`)

func (s *identity) limit(ctx context.Context, source, email string, login bool) ([]string, error) {
	prefix := "rate:action:"
	if login {
		prefix = "rate:login:"
	}
	keys := []string{prefix + "source:" + source, prefix + "account:" + base64.RawURLEncoding.EncodeToString(digest(email))}
	n, err := reserve.Run(ctx, s.cache, keys, 30, 5).Int()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, failure(connect.CodeResourceExhausted)
	}
	return keys, nil
}
func (s *identity) issue(ctx context.Context, q *db.Queries, a db.Account, purpose string, life time.Duration) error {
	if len(s.mailKey) < 32 {
		return failure(connect.CodeUnavailable)
	}
	id := pgtype.UUID{Bytes: uuid.New(), Valid: true}
	return q.Issue(ctx, db.IssueParams{OwnerID: a.ID, Purpose: purpose, Digest: digest(mailToken(s.mailKey, id.String())), Expires: stamp(s.now().Add(life)), ID: id})
}
func (s *identity) execute(ctx context.Context, h http.Header, msg any, out *result) error {
	invalid := failure(connect.CodeInvalidArgument)
	denied := failure(connect.CodePermissionDenied)
	unauth := failure(connect.CodeUnauthenticated)
	_, read := msg.(*v1.CurrentUserRequest)
	if !read && (h.Get("Origin") == "" || h.Get("Origin") != h.Get("X-Edge-Origin") || !strings.HasPrefix(h.Get("Origin"), "https://")) {
		return denied
	}
	key, st, err := s.load(ctx, h)
	if errors.Is(err, redis.Nil) && read {
		return s.rotate(ctx, "", db.Account{}, out)
	}
	if errors.Is(err, redis.Nil) {
		return unauth
	}
	if err != nil {
		return err
	}
	if !read && !hmac.Equal([]byte(h.Get("X-CSRF")), []byte(st.CSRF)) {
		return denied
	}
	if read && !st.ID.Valid {
		out.csrf = st.CSRF
		return nil
	}
	if _, logout := msg.(*v1.SignOutRequest); logout {
		if !st.ID.Valid {
			return unauth
		}
		return s.rotate(ctx, key, db.Account{}, out)
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return failure(connect.CodeResourceExhausted)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if _, admin := msg.(*v1.SetAccountStatusRequest); admin {
		if err = q.LockAdmins(ctx); err != nil {
			return err
		}
	}
	var actor db.Account
	if st.ID.Valid {
		actor, err = q.IdentityByID(ctx, st.ID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if !actor.Active || !actor.Verified || actor.AuthVersion != st.Version {
			if read {
				return s.rotate(ctx, key, db.Account{}, out)
			}
			return unauth
		}
	}
	source := h.Get("X-Edge-Source")
	switch m := msg.(type) {
	case *v1.CurrentUserRequest:
		out.user = safe(actor)
		out.csrf = st.CSRF
	case *v1.RegisterRequest:
		email := normalized(m.Email)
		if email == "" || !validPassword(m.Password) {
			return invalid
		}
		if _, err = s.limit(ctx, source, email, false); err != nil {
			return err
		}
		a, e := q.Register(ctx, db.RegisterParams{Email: email, PasswordHash: password(m.Password, random())})
		if errors.Is(e, pgx.ErrNoRows) {
			a, e = q.IdentityByEmail(ctx, email)
		}
		if e != nil {
			return e
		}
		if len(s.mailKey) < 32 {
			return failure(connect.CodeUnavailable)
		}
		if a.Active && !a.Verified {
			err = s.issue(ctx, q, a, "verify", 24*time.Hour)
		}
	case *v1.RequestResetRequest:
		email := normalized(m.Email)
		if email == "" {
			return invalid
		}
		if len(s.mailKey) < 32 {
			return failure(connect.CodeUnavailable)
		}
		if _, err = s.limit(ctx, source, email, false); err != nil {
			return err
		}
		a, e := q.IdentityByEmail(ctx, email)
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		if e != nil {
			return e
		}
		if a.Active && a.Verified {
			err = s.issue(ctx, q, a, "reset", 15*time.Minute)
		}
	case *v1.VerifyRequest, *v1.CompleteResetRequest:
		token, purpose := "", "verify"
		reset, isReset := msg.(*v1.CompleteResetRequest)
		if isReset {
			token = reset.Token
			purpose = "reset"
			if !validPassword(reset.Password) {
				return invalid
			}
		} else {
			token = msg.(*v1.VerifyRequest).Token
		}
		id, e := q.Consume(ctx, db.ConsumeParams{Digest: digest(token), Purpose: purpose, Stamp: stamp(s.now())})
		if errors.Is(e, pgx.ErrNoRows) {
			return invalid
		}
		if e != nil {
			return e
		}
		if isReset {
			err = q.Rotate(ctx, db.RotateParams{ID: id, Hash: password(reset.Password, random())})
		} else {
			err = q.Verify(ctx, id)
		}
	case *v1.SignInRequest:
		email := normalized(m.Email)
		keys, e := s.limit(ctx, source, email, true)
		if e != nil {
			return e
		}
		a, e := q.IdentityByEmail(ctx, email)
		if e != nil && !errors.Is(e, pgx.ErrNoRows) {
			return e
		}
		if !matches(m.Password, a.PasswordHash) || !a.Active || !a.Verified {
			return unauth
		}
		for _, k := range keys {
			if e = s.cache.Eval(ctx, "if redis.call('exists',KEYS[1])==1 then return redis.call('decr',KEYS[1]) end", []string{k}).Err(); e != nil && !errors.Is(e, redis.Nil) {
				return e
			}
		}
		out.user = safe(a)
		return s.rotate(ctx, key, a, out)
	default:
		if !actor.ID.Valid {
			return unauth
		}
		switch req := msg.(type) {
		case adminAction:
			if actor.Role != "admin" {
				return denied
			}
			err = req(q, actor.ID)
		case *v1.UpdateSettingsRequest:
			if req.NewPassword != "" {
				if !validPassword(req.NewPassword) {
					return invalid
				}
				if _, err = s.limit(ctx, source, "change:"+actor.Email, false); err != nil {
					return err
				}
				if !matches(req.CurrentPassword, actor.PasswordHash) {
					return unauth
				}
				err = q.Rotate(ctx, db.RotateParams{ID: actor.ID, Hash: password(req.NewPassword, random())})
			} else {
				if req.Theme != "dark" && req.Theme != "light" {
					return invalid
				}
				actor, err = q.Preferences(ctx, db.PreferencesParams{ID: actor.ID, Theme: req.Theme})
				out.user = safe(actor)
				out.csrf = st.CSRF
			}
		case *v1.RevokeSessionsRequest:
			err = q.Rotate(ctx, db.RotateParams{ID: actor.ID})
		case *v1.SetAccountStatusRequest:
			if actor.Role != "admin" {
				return denied
			}
			var id pgtype.UUID
			if req.Version == 0 || req.Version > 2147483647 || id.Scan(req.Id) != nil || strings.TrimSpace(req.Reason) == "" || (req.Role != "admin" && req.Role != "member") {
				return invalid
			}
			out.version, err = q.Manage(ctx, db.ManageParams{ID: id, Actor: actor.ID, Role: req.Role, Active: req.Active, Version: int32(req.Version), Reason: req.Reason})
			if errors.Is(err, pgx.ErrNoRows) {
				return failure(connect.CodeAborted)
			}
		default:
			return denied
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func respond[T any](out result, err error, value *T) (*connect.Response[T], error) {
	if err != nil {
		if connect.CodeOf(err) == connect.CodeUnknown {
			err = failure(connect.CodeUnavailable)
		}
		return nil, err
	}
	res := connect.NewResponse(value)
	res.Header().Set("Cache-Control", "no-store")
	if out.cookie != "" {
		res.Header().Set("Set-Cookie", out.cookie)
	}
	return res, nil
}
func (s *identity) CurrentUser(ctx context.Context, r *connect.Request[v1.CurrentUserRequest]) (*connect.Response[v1.CurrentUserResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.CurrentUserResponse{User: out.user, Csrf: out.csrf})
}
func (s *identity) Register(ctx context.Context, r *connect.Request[v1.RegisterRequest]) (*connect.Response[v1.RegisterResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.RegisterResponse{Accepted: true})
}
func (s *identity) Verify(ctx context.Context, r *connect.Request[v1.VerifyRequest]) (*connect.Response[v1.VerifyResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.VerifyResponse{Verified: true})
}
func (s *identity) SignIn(ctx context.Context, r *connect.Request[v1.SignInRequest]) (*connect.Response[v1.SignInResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.SignInResponse{User: out.user, Csrf: out.csrf})
}
func (s *identity) SignOut(ctx context.Context, r *connect.Request[v1.SignOutRequest]) (*connect.Response[v1.SignOutResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.SignOutResponse{Cleared: true})
}
func (s *identity) RequestReset(ctx context.Context, r *connect.Request[v1.RequestResetRequest]) (*connect.Response[v1.RequestResetResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.RequestResetResponse{Accepted: true})
}
func (s *identity) CompleteReset(ctx context.Context, r *connect.Request[v1.CompleteResetRequest]) (*connect.Response[v1.CompleteResetResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.CompleteResetResponse{Reset_: true})
}
func (s *identity) UpdateSettings(ctx context.Context, r *connect.Request[v1.UpdateSettingsRequest]) (*connect.Response[v1.UpdateSettingsResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.UpdateSettingsResponse{User: out.user, Csrf: out.csrf})
}
func (s *identity) RevokeSessions(ctx context.Context, r *connect.Request[v1.RevokeSessionsRequest]) (*connect.Response[v1.RevokeSessionsResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.RevokeSessionsResponse{Revoked: true})
}
func (s *identity) SetAccountStatus(ctx context.Context, r *connect.Request[v1.SetAccountStatusRequest]) (*connect.Response[v1.SetAccountStatusResponse], error) {
	var out result
	err := s.execute(ctx, r.Header(), r.Msg, &out)
	return respond(out, err, &v1.SetAccountStatusResponse{Version: uint32(out.version)})
}
