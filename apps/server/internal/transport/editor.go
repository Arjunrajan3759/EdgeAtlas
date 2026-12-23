package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type adminAction func(*db.Queries, pgtype.UUID) error
type editRequest struct {
	action, id, reason, key, raw string
	version                      uint32
	board                        *v1.Board
}

func editView(e db.Editorial) (*v1.Editorial, error) {
	v := &v1.Editorial{Id: e.ID.String(), Version: uint32(e.Version), State: e.State}
	if e.Base.Valid {
		v.Release = e.Base.String()
	}
	if e.JobID.Valid {
		v.JobId = e.JobID.String()
	}
	return v, json.Unmarshal(e.Payload, &v.Boards)
}
func (s *identity) administer(ctx context.Context, h http.Header, msg any) (*v1.AuditResponse, error) {
	out := new(v1.AuditResponse)
	action := adminAction(func(q *db.Queries, actor pgtype.UUID) error {
		if a, read := msg.(*v1.AuditRequest); read {
			id := pgtype.UUID{Valid: true}
			if a.Id != "" && id.Scan(a.Id) != nil {
				return failure(connect.CodeInvalidArgument)
			}
			history, err := q.EditorialHistory(ctx, db.EditorialHistoryParams{Target: id, Version: int32(a.Version), Viewer: actor})
			if err != nil {
				return err
			}
			for _, e := range history {
				view, err := editView(e)
				if err != nil {
					return err
				}
				out.History = append(out.History, view)
			}
			accounts, err := q.ManagedAccounts(ctx)
			if err != nil {
				return err
			}
			for _, a := range accounts {
				out.Accounts = append(out.Accounts, &v1.ManagedAccount{Id: a.ID.String(), Email: a.Email, Role: a.Role, Active: a.Active, Version: uint32(a.AuthVersion)})
			}
			logs, err := q.RecentAudit(ctx)
			if err != nil {
				return err
			}
			for _, entry := range logs {
				out.Events = append(out.Events, &v1.Event{Actor: entry.Actor.String(), Action: entry.Action, Reason: entry.Reason, Target: entry.TargetID.String(), Changes: string(entry.Changes), Occurred: entry.Occurred.Time.UTC().Format(time.RFC3339Nano)})
			}
			return nil
		}
		if err := q.LockEditorial(ctx); err != nil {
			return err
		}
		var req editRequest
		switch m := msg.(type) {
		case *v1.DraftRequest:
			req = editRequest{action: "draft", board: m.Board, id: m.Id, version: m.Version, reason: m.Reason, key: m.Key}
		case *v1.PreviewImportRequest:
			req = editRequest{action: "preview", raw: m.Csv, reason: "CSV validation"}
		case *v1.ConfirmImportRequest:
			req = editRequest{action: "confirm", id: m.Id, version: m.Version, reason: m.Reason, key: m.Key}
		case *v1.ReviewRequest:
			req = editRequest{action: "review", id: m.Id, version: m.Version, reason: m.Reason}
		case *v1.PublishRequest:
			req = editRequest{action: "publish", id: m.Id, version: m.Version, reason: m.Reason}
		case *v1.ArchiveRequest:
			req = editRequest{action: "archive", id: m.Id, version: m.Version, reason: m.Reason}
		default:
			return failure(connect.CodePermissionDenied)
		}
		data, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		out.Edit, err = s.edit(ctx, q, actor, req, digest(string(data)))
		return err
	})
	err := s.execute(ctx, h, action, &result{})
	var sqlErr *pgconn.PgError
	if errors.As(err, &sqlErr) && sqlErr.Code == "23505" {
		err = failure(connect.CodeAlreadyExists)
	}
	return out, err
}
func (s *identity) edit(ctx context.Context, q *db.Queries, actor pgtype.UUID, r editRequest, hash []byte) (*v1.Editorial, error) {
	invalid := failure(connect.CodeInvalidArgument)
	stale := failure(connect.CodeAborted)
	if strings.TrimSpace(r.reason) == "" || len(r.reason) > 500 || strings.ContainsRune(r.reason, 0) || r.version > 2147483646 {
		return nil, invalid
	}
	next := db.SaveEditParams{Actor: actor, Fingerprint: hash, Version: 1, ID: pgtype.UUID{Bytes: uuid.New(), Valid: true}}
	if r.action == "draft" || r.action == "confirm" {
		if strings.TrimSpace(r.key) == "" || len(r.key) > 100 {
			return nil, invalid
		}
		next.ReceiptKey = pgtype.Text{String: r.action + ":" + r.key, Valid: true}
		prior, e := q.ReceiptEdit(ctx, db.ReceiptEditParams{Actor: actor, ReceiptKey: next.ReceiptKey})
		if e == nil {
			if !bytes.Equal(prior.Fingerprint, hash) {
				return nil, stale
			}
			return editView(prior)
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return nil, e
		}
	}
	head, err := q.HeadRelease(ctx)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	next.Base = head
	var previous db.Editorial
	var rows []*v1.Board
	var target pgtype.UUID
	if r.id != "" {
		if target.Scan(r.id) != nil {
			return nil, invalid
		}
		if r.action != "archive" {
			previous, err = q.LatestEdit(ctx, target)
			if errors.Is(err, pgx.ErrNoRows) && r.action == "draft" {
				current, e := q.Lookup(ctx, target)
				if errors.Is(e, pgx.ErrNoRows) {
					return nil, stale
				}
				if e != nil {
					return nil, e
				}
				match, e := q.MatchRevision(ctx, db.MatchRevisionParams{ID: current.RevisionID, Version: int32(r.version), Model: r.board.GetModel(), Name: r.board.GetMaker()})
				if e != nil {
					return nil, e
				}
				if !match {
					return nil, stale
				}
			} else {
				if errors.Is(err, pgx.ErrNoRows) {
					return nil, stale
				}
				if err != nil {
					return nil, err
				}
				if previous.State == "preview" && previous.Actor != actor {
					return nil, failure(connect.CodePermissionDenied)
				}
				if previous.Version != int32(r.version) || previous.Base != head {
					return nil, stale
				}
				next.ID = target
				next.Version = previous.Version + 1
				next.JobID = previous.JobID
				if err = json.Unmarshal(previous.Payload, &rows); err != nil {
					return nil, err
				}
			}
		}
	} else if r.version != 0 || r.action != "draft" && r.action != "preview" {
		return nil, invalid
	}
	var issues []string
	now := s.now()
	switch r.action {
	case "preview", "confirm":
		next.State = "preview"
		next.OriginalCsv = r.raw
		if r.action == "confirm" {
			if previous.State != "preview" {
				return nil, stale
			}
			next.State = "draft"
			next.OriginalCsv = previous.OriginalCsv
		}
		known, e := q.DuplicateBoard(ctx)
		if e != nil {
			return nil, e
		}
		rows, issues, err = parseImport(next.OriginalCsv, known, now)
		if err != nil {
			return nil, err
		}
		if len(issues) > 0 {
			if r.action == "confirm" {
				return nil, invalid
			}
			return &v1.Editorial{State: "invalid", Issues: issues}, nil
		}
		if r.action == "confirm" {
			next.JobID, err = q.ImportDone(ctx, db.ImportDoneParams{OwnerID: actor, OperationKey: next.ReceiptKey.String, RequestDigest: hash, Payload: []byte(`{"type":"catalogue"}`)})
			if err != nil {
				return nil, err
			}
		}
	case "draft":
		if previous.ID.Valid && (previous.State != "draft" && previous.State != "reviewed" || len(rows) != 1) {
			return nil, stale
		}
		if err = cleanBoard(r.board); err != nil {
			return nil, err
		}
		next.State = "draft"
		rows = []*v1.Board{r.board}
		issues = boardIssues(r.board, now)
	case "review", "publish":
		if r.action == "review" && previous.State != "draft" || r.action == "publish" && previous.State != "reviewed" {
			return nil, stale
		}
		for _, b := range rows {
			if len(boardIssues(b, now)) != 0 {
				return nil, invalid
			}
		}
		if len(rows) == 0 {
			return nil, invalid
		}
		next.State = "reviewed"
		if r.action == "publish" {
			next.State = "published"
		}
	case "archive":
		next.State = "archived"
	}
	if next.State == "published" || next.State == "archived" {
		release, e := q.CreateRelease(ctx, actor)
		if e != nil {
			return nil, e
		}
		if head.Valid {
			if e = q.CopyListings(ctx, db.CopyListingsParams{NextID: release, PriorID: head}); e != nil {
				return nil, e
			}
		}
		if next.State == "archived" {
			n, e := q.Unlist(ctx, db.UnlistParams{NextID: release, VariantID: target, Version: int32(r.version)})
			if e != nil {
				return nil, e
			}
			if n != 1 {
				return nil, stale
			}
		} else {
			ids, e := q.ReleaseBatch(ctx, db.ReleaseBatchParams{NextID: release, EditID: target, Version: previous.Version})
			if e != nil {
				return nil, e
			}
			if len(ids) != len(rows) {
				return nil, stale
			}
		}
		if head.Valid {
			n, e := q.Advance(ctx, db.AdvanceParams{NextID: release, Expected: head})
			if e != nil {
				return nil, e
			}
			if n != 1 {
				return nil, stale
			}
		} else if e = q.StartRelease(ctx, release); e != nil {
			return nil, e
		}
		next.Base = release
	}
	next.Payload, err = json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	if err = q.SaveEdit(ctx, next); err != nil {
		return nil, err
	}
	changes, _ := json.Marshal(map[string]any{"from": previous.State, "to": next.State, "version": next.Version, "count": len(rows), "release": next.Base, "target": r.id, "edit": next.ID})
	if r.action != "archive" {
		target = next.ID
	}
	if err = q.EditAudit(ctx, db.EditAuditParams{Actor: actor, Action: r.action, TargetID: target, Reason: r.reason, Changes: changes}); err != nil {
		return nil, err
	}
	v := &v1.Editorial{Id: next.ID.String(), Version: uint32(next.Version), State: next.State, Boards: rows, Issues: issues}
	if next.Base.Valid {
		v.Release = next.Base.String()
	}
	if next.JobID.Valid {
		v.JobId = next.JobID.String()
	}
	return v, nil
}
func (s *identity) Released(ctx context.Context, r *connect.Request[v1.ReleasedRequest]) (*connect.Response[v1.ReleasedResponse], error) {
	m := r.Msg
	if m.Country == "" {
		m.Country = "IN"
	}
	if m.Currency == "" {
		m.Currency = "INR"
	}
	if m.Bundle == "" {
		m.Bundle = "board"
	}
	if !marketCode.MatchString(m.Country) || !currencyCode.MatchString(m.Currency) || m.Page > 100000 || len(m.Bundle) > 100 {
		return nil, failure(connect.CodeInvalidArgument)
	}
	now := s.now()
	rows, err := db.New(s.pool).ReleasedBoards(ctx, db.ReleasedBoardsParams{Market: m.Country, Money: m.Currency, PackageName: m.Bundle, AsOf: stamp(now), SkipCount: int32(max(m.Page, 1)-1) * 50})
	if err != nil {
		return nil, failure(connect.CodeUnavailable)
	}
	out := new(v1.ReleasedResponse)
	for _, row := range rows {
		out.Release = row.ReleaseID.String()
		out.Total = uint32(row.Total)
		b := new(v1.Board)
		if json.Unmarshal(row.Display, b) != nil {
			return nil, failure(connect.CodeInternal)
		}
		b.OtherValue = ""
		b.OtherDate = ""
		b.OtherUrl = ""
		if row.MetricState != "known" {
			b.Value = ""
		}
		b.Seller = row.Seller
		b.Amount = row.Amount
		b.Stock = row.Stock
		b.Country = row.Country
		b.Currency = row.Currency
		b.Bundle = row.Bundle
		b.OfferUrl = row.Url
		b.Observed = ""
		if row.Observed.Valid {
			b.Observed = row.Observed.Time.UTC().Format(time.RFC3339Nano)
		}
		old := row.Observed.Valid && !fresh(row.Observed.Time, now)
		out.Items = append(out.Items, &v1.ReleasedBoard{Board: b, Id: row.VariantID.String(), Revision: row.RevisionID.String(), Version: uint32(row.Version), MetricState: row.MetricState, Stale: old, EligibleOffer: row.Stock == "in" && !old && row.Observed.Valid})
	}
	return connect.NewResponse(out), nil
}
func (s *identity) Draft(ctx context.Context, r *connect.Request[v1.DraftRequest]) (*connect.Response[v1.DraftResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.DraftResponse{Edit: data.Edit})
}
func (s *identity) PreviewImport(ctx context.Context, r *connect.Request[v1.PreviewImportRequest]) (*connect.Response[v1.PreviewImportResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.PreviewImportResponse{Edit: data.Edit})
}
func (s *identity) ConfirmImport(ctx context.Context, r *connect.Request[v1.ConfirmImportRequest]) (*connect.Response[v1.ConfirmImportResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.ConfirmImportResponse{Edit: data.Edit})
}
func (s *identity) Review(ctx context.Context, r *connect.Request[v1.ReviewRequest]) (*connect.Response[v1.ReviewResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.ReviewResponse{Edit: data.Edit})
}
func (s *identity) Publish(ctx context.Context, r *connect.Request[v1.PublishRequest]) (*connect.Response[v1.PublishResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.PublishResponse{Edit: data.Edit})
}
func (s *identity) Archive(ctx context.Context, r *connect.Request[v1.ArchiveRequest]) (*connect.Response[v1.ArchiveResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, &v1.ArchiveResponse{Edit: data.Edit})
}
func (s *identity) Audit(ctx context.Context, r *connect.Request[v1.AuditRequest]) (*connect.Response[v1.AuditResponse], error) {
	data, err := s.administer(ctx, r.Header(), r.Msg)
	return respond(result{}, err, data)
}
