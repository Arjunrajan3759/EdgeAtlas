package transport

import (
	"cmp"
	"connectrpc.com/connect"
	"context"
	"encoding/json"
	d "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/domain"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/types/known/timestamppb"
	"math/big"
	"time"
)

func requirements(m *v1.EvaluateRequest) d.Request {
	r := d.Request{Version: m.Version, Country: cmp.Or(m.Country, "IN"), Currency: cmp.Or(m.Currency, "INR"), Bundle: cmp.Or(m.Bundle, "board"), Pool: cmp.Or(m.Pool, "ram"), Unit: cmp.Or(m.Unit, "FPS"), Scope: cmp.Or(m.Scope, "board"), MinimumPrice: m.MinimumPrice, Budget: m.Budget, MinimumSpeed: m.MinimumSpeed, MaximumWatts: m.MaximumWatts, MinimumBytes: m.MinimumBytes, Standalone: m.Standalone, Host: m.Host, Connector: m.Connector, Protocol: m.Protocol, Interfaces: m.Interfaces, Native: m.NativeSoftware, Preferred: m.PreferredSoftware, AllowConversion: m.AllowConversion, IncludeDiscontinued: m.IncludeDiscontinued, Precision: m.Precision, Sparsity: m.Sparsity, Workload: m.Workload, Page: int(cmp.Or(m.Page.GetNumber(), 1)), Size: int(cmp.Or(m.Page.GetSize(), 20)), Weights: [5]float64{30, 25, 20, 15, 10}}
	if w := m.Weights; w != nil {
		r.Weights = [5]float64{w.Performance, w.Efficiency, w.Affordability, w.Memory, w.Software}
	}
	return r
}
func fraction(n *big.Rat) string {
	if n == nil {
		return ""
	}
	return n.RatString()
}
func evidence(s d.Source) *v1.Reference {
	return &v1.Reference{Url: s.URL, Title: s.Title, Date: s.Date, Path: s.Path}
}
func sources(refs []d.Source) []*v1.Reference {
	var out []*v1.Reference
	for _, s := range refs {
		out = append(out, evidence(s))
	}
	return out
}
func recommendation(row d.Result, criteria [5]d.Criterion) *v1.Recommendation {
	c := row.Candidate
	item := &v1.Recommendation{Id: c.ID, RevisionId: c.Revision, Model: c.Model, Maker: c.Maker, Source: evidence(c.Source), ProfileId: row.ProfileID, Advantage: row.Advantage, TradeOff: row.TradeOff, Basis: row.Basis}
	if row.Score != nil {
		value := fraction(row.Score)
		item.Score = &value
		item.DisplayScore = row.Score.FloatString(1)
	}
	for _, a := range row.Assessments {
		mode := &v1.ModeDecision{Id: a.ID, Name: a.Name, Status: a.Status}
		for _, x := range a.Checks {
			mode.Decisions = append(mode.Decisions, &v1.Decision{Requirement: x.Requirement, Status: x.Status, Detail: x.Detail, Evidence: sources(x.Sources)})
		}
		item.Modes = append(item.Modes, mode)
	}
	if row.Status == d.Confirmed {
		for i, m := range row.Metrics {
			item.Contributions = append(item.Contributions, &v1.Contribution{Name: criteria[i].Name, Original: cmp.Or(m.Label, "Unknown"), Points: fraction(m.Points), Evidence: sources(m.Sources)})
		}
	}
	return item
}
func (s server) Evaluate(ctx context.Context, req *connect.Request[v1.EvaluateRequest]) (*connect.Response[v1.EvaluateResponse], error) {
	r := requirements(req.Msg)
	if !r.Valid() {
		return nil, failure(connect.CodeInvalidArgument)
	}
	store, ok := s.store.(discoverer)
	if !ok {
		return nil, failure(connect.CodeUnavailable)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	args := db.DiscoverParams{IncludeRules: true, AsOf: stamp(now), Market: r.Country, Money: r.Currency, PackageName: r.Bundle, Ids: []pgtype.UUID{}, Makers: []string{}, Categories: []string{}}
	head, rows, err := store.Discovery(ctx, args)
	if err != nil {
		return nil, failure(connect.CodeUnavailable)
	}
	if req.Msg.ReleaseId != "" && req.Msg.ReleaseId != head {
		return nil, failure(connect.CodeFailedPrecondition)
	}
	in := d.Input{At: now, Release: head, Request: r}
	for _, row := range rows {
		p, err := product(row, args)
		if err != nil {
			return nil, failure(connect.CodeInternal)
		}
		b := p.Board
		c := d.Candidate{ID: p.Id, Revision: p.RevisionId, Maker: b.Maker, Model: p.Model, Host: b.Host, Lifecycle: b.Lifecycle, Source: d.Source{URL: b.Url, Title: b.Title, Date: b.Retrieved, Path: b.Section}}
		for _, mode := range p.Modes {
			c.Modes = append(c.Modes, d.Mode{ID: mode.Id, Name: mode.Name})
		}
		if len(row.Rules) > 0 && json.Unmarshal(row.Rules, &c.Facts) != nil {
			return nil, failure(connect.CodeInternal)
		}
		if p.Price != nil {
			c.Offers = []d.Offer{{ID: row.OfferID, Price: b.Amount, Country: b.Country, Currency: b.Currency, Bundle: b.Bundle, Stock: true, Observed: row.Observed.Time.UTC(), Source: d.Source{URL: b.OfferUrl, Title: b.Seller, Date: b.Observed, Path: "offer"}}}
		}
		in.Candidates = append(in.Candidates, c)
	}
	report, err := d.Evaluate(in)
	if err != nil {
		return nil, failure(connect.CodeInternal)
	}
	replay, err := json.Marshal(in)
	if err != nil {
		return nil, failure(connect.CodeInternal)
	}
	out := &v1.EvaluateResponse{Version: r.Version, ReleaseId: head, EvaluatedAt: timestamppb.New(now), Replay: replay}
	for _, c := range report.Criteria {
		out.Criteria = append(out.Criteria, &v1.Criterion{Name: c.Name, InactiveReason: c.Reason, RelativeWeight: fraction(c.Share), Minimum: fraction(c.Low), Maximum: fraction(c.High)})
	}
	for _, g := range report.Groups {
		group := &v1.RecommendationGroup{Status: g.Status, Total: uint32(g.Total)}
		for _, row := range g.Items {
			group.Items = append(group.Items, recommendation(row, report.Criteria))
		}
		out.Groups = append(out.Groups, group)
	}
	return connect.NewResponse(out), nil
}
