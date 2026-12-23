package transport

import (
	"cmp"
	"connectrpc.com/connect"
	"context"
	"encoding/json"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/domain"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/protobuf/types/known/timestamppb"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type discoverer interface {
	Discovery(context.Context, db.DiscoverParams) (string, []db.DiscoverRow, error)
}

var filterDecimal = regexp.MustCompile(`^[0-9]{1,20}([.][0-9]{1,10})?$`)

func number(s string) *big.Rat { n, _ := new(big.Rat).SetString(s); return n }
func norm(s string) string     { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func all(have, want []string) bool {
	for _, w := range want {
		if !slices.ContainsFunc(have, func(h string) bool { return norm(h) == norm(w) }) {
			return false
		}
	}
	return true
}
func product(row db.DiscoverRow, a db.DiscoverParams) (*v1.Product, error) {
	b := new(v1.Board)
	p := &v1.Product{Id: row.VariantID.String(), RevisionId: row.RevisionID.String(), Model: row.Model, Board: b, MetricState: row.MetricState, Interfaces: row.Ports, Software: row.Packages, Dependencies: row.Needs}
	for _, j := range []struct {
		raw  []byte
		dest any
	}{{row.Board, b}, {row.Modes, &p.Modes}, {row.Refs, &p.Sources}} {
		if len(j.raw) > 0 {
			if err := json.Unmarshal(j.raw, j.dest); err != nil {
				return nil, err
			}
		}
	}
	if row.MetricState != "known" {
		b.Value = ""
	}
	for _, v := range row.Capacities {
		c := &v1.Capacity{Unit: "bytes"}
		if v != "" {
			x, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return nil, err
			}
			c.Value = &x
		}
		p.Memory = append(p.Memory, c)
	}
	if row.Price != "" {
		p.Price = &v1.Money{Currency: a.Money, Amount: row.Price, ObservedAt: timestamppb.New(row.Observed.Time)}
		b.Seller, b.Amount, b.Country, b.Currency, b.Bundle, b.OfferUrl, b.Stock, b.Observed = row.Seller, row.Price, a.Market, a.Money, a.PackageName, row.Link, "in", row.Observed.Time.UTC().Format(time.RFC3339Nano)
	}
	return p, nil
}
func (s server) load(ctx context.Context, m *v1.ListVariantsRequest, ids []string) (string, []*v1.Product, error) {
	invalid := failure(connect.CodeInvalidArgument)
	a := db.DiscoverParams{Market: cmp.Or(m.Country, "IN"), Money: cmp.Or(m.Currency, "INR"), PackageName: cmp.Or(m.Bundle, "board"), AsOf: stamp(time.Now()), Ids: []pgtype.UUID{}, Makers: []string{}, Categories: []string{}, Term: norm(m.Query), Standalone: m.Standalone}
	if !marketCode.MatchString(a.Market) || !currencyCode.MatchString(a.Money) || len(a.PackageName) > 100 || len(m.Query) > 200 || !slices.Contains([]string{"", "name", "price", "performance"}, m.Sort) || m.MinimumBytes != nil && m.MaximumBytes != nil && *m.MinimumBytes > *m.MaximumBytes {
		return "", nil, invalid
	}
	for _, v := range []string{m.MinimumFps, m.MaximumWatts, m.Budget} {
		if v != "" && !filterDecimal.MatchString(v) {
			return "", nil, invalid
		}
	}
	for _, list := range [][]string{m.Classes, m.Makers, m.Interfaces, m.Software} {
		if len(list) > 50 {
			return "", nil, invalid
		}
		for _, v := range list {
			if norm(v) == "" || len(v) > 160 {
				return "", nil, invalid
			}
		}
	}
	for _, v := range m.Classes {
		if !slices.Contains([]string{"sbc", "module", "kit", "accelerator", "system"}, norm(v)) {
			return "", nil, invalid
		}
		a.Categories = append(a.Categories, norm(v))
	}
	for _, v := range m.Makers {
		a.Makers = append(a.Makers, norm(v))
	}
	for _, v := range ids {
		var u pgtype.UUID
		if u.Scan(v) != nil || slices.Contains(a.Ids, u) {
			return "", nil, invalid
		}
		a.Ids = append(a.Ids, u)
	}
	store, ok := s.store.(discoverer)
	if !ok {
		return "", nil, failure(connect.CodeUnavailable)
	}
	release, rows, err := store.Discovery(ctx, a)
	if err != nil {
		return "", nil, failure(connect.CodeUnavailable)
	}
	if m.GetReleaseId() != "" && m.GetReleaseId() != release {
		return "", nil, failure(connect.CodeFailedPrecondition)
	}
	var items []*v1.Product
	for _, r := range rows {
		p, err := product(r, a)
		if err != nil {
			return "", nil, failure(connect.CodeInternal)
		}
		if !all(p.Interfaces, m.Interfaces) || !all(p.Software, m.Software) {
			continue
		}
		if m.Budget != "" && (p.Price == nil || number(p.Price.Amount).Cmp(number(m.Budget)) > 0) {
			continue
		}
		if (m.MinimumBytes != nil || m.MaximumBytes != nil) && !slices.ContainsFunc(p.Memory, func(c *v1.Capacity) bool {
			return c.Value != nil && *c.Value >= m.GetMinimumBytes() && (m.MaximumBytes == nil || *c.Value <= *m.MaximumBytes)
		}) {
			continue
		}
		if (m.MinimumFps != "" || m.MaximumWatts != "") && !slices.ContainsFunc(p.Modes, func(mode *v1.Mode) bool {
			pair := readings(mode)
			return !pair.Ambiguous && (m.MinimumFps == "" || pair.Complete() && pair.FPS.Cmp(number(m.MinimumFps)) >= 0) && (m.MaximumWatts == "" || pair.Watts != nil && pair.Watts.Cmp(number(m.MaximumWatts)) <= 0)
		}) {
			continue
		}
		items = append(items, p)
	}
	return release, items, nil
}

func readings(mode *v1.Mode) domain.Pair {
	var p domain.Pair
	for _, r := range mode.Readings {
		if r.State != "known" || r.Basis != "measured" || !(r.Unit == "FPS" && r.Statistic == "throughput" || r.Unit == "W" && r.Statistic == "typical") {
			continue
		}
		b := domain.Basis{Mode: mode.Name, Scope: r.Scope, Precision: r.Precision, Sparsity: r.Sparsity, Method: r.Method, Workload: r.Workload}
		if p.Mode != "" && p.Basis != b {
			p.Ambiguous = true
		}
		p.Basis = b
		if r.Unit == "FPS" {
			p.Ambiguous = p.Ambiguous || p.FPS != nil
			p.FPS = number(r.Value)
		} else {
			p.Ambiguous = p.Ambiguous || p.Watts != nil
			p.Watts = number(r.Value)
		}
	}
	return p
}
func facets(count map[string]uint32) []*v1.Facet {
	var result []*v1.Facet
	for name, n := range count {
		result = append(result, &v1.Facet{Name: name, Count: n})
	}
	slices.SortFunc(result, func(a, b *v1.Facet) int { return strings.Compare(a.Name, b.Name) })
	return result
}
func (s server) ListVariants(ctx context.Context, req *connect.Request[v1.ListVariantsRequest]) (*connect.Response[v1.ListVariantsResponse], error) {
	m := req.Msg
	var ids []string
	if m.VariantId != nil {
		ids = []string{*m.VariantId}
	}
	release, items, err := s.load(ctx, m, ids)
	if err != nil {
		return nil, err
	}
	makers, classes := map[string]uint32{}, map[string]uint32{}
	values := map[string]*big.Rat{}
	var basis domain.Basis
	mixed := false
	for _, p := range items {
		makers[p.Board.Maker]++
		classes[p.Board.Category]++
		if m.Sort == "price" {
			values[p.Id] = number(p.GetPrice().GetAmount())
		}
		if m.Sort == "performance" && len(p.Modes) == 1 {
			pair := readings(p.Modes[0])
			if pair.Complete() {
				if basis.Mode != "" && basis != pair.Basis {
					mixed = true
				}
				basis = pair.Basis
				values[p.Id] = pair.FPS
			}
		}
	}
	if mixed {
		clear(values)
	}
	slices.SortFunc(items, func(a, b *v1.Product) int {
		if m.Sort == "price" || m.Sort == "performance" {
			x, y := values[a.Id], values[b.Id]
			if x == nil && y != nil {
				return 1
			}
			if x != nil && y == nil {
				return -1
			}
			if x != nil {
				n := x.Cmp(y)
				if m.Sort == "performance" {
					n = -n
				}
				if n != 0 {
					return n
				}
			}
		} else if n := strings.Compare(norm(a.Model), norm(b.Model)); n != 0 {
			return n
		}
		return strings.Compare(a.Id, b.Id)
	})
	size := int(cmp.Or(m.Page.GetSize(), 20))
	start := min(len(items), int(max(1, m.Page.GetNumber())-1)*size)
	return connect.NewResponse(&v1.ListVariantsResponse{ReleaseId: release, Total: uint32(len(items)), Makers: facets(makers), Classes: facets(classes), Products: items[start:min(len(items), start+size)]}), nil
}

func (s server) Compare(ctx context.Context, req *connect.Request[v1.CompareRequest]) (*connect.Response[v1.CompareResponse], error) {
	m := req.Msg
	ids := []string{}
	for _, sel := range m.Selections {
		ids = append(ids, sel.Id)
	}
	release, items, err := s.load(ctx, &v1.ListVariantsRequest{ReleaseId: &m.ReleaseId, Country: m.Country, Currency: m.Currency, Bundle: m.Bundle}, ids)
	if err != nil {
		return nil, err
	}
	out := &v1.CompareResponse{ReleaseId: release}
	var basis domain.Basis
	for _, sel := range m.Selections {
		idx := slices.IndexFunc(items, func(p *v1.Product) bool { return strings.EqualFold(p.Id, sel.Id) })
		if idx < 0 {
			return nil, failure(connect.CodeNotFound)
		}
		p := items[idx]
		out.Products = append(out.Products, p)
		i := slices.IndexFunc(p.Modes, func(mode *v1.Mode) bool { return sel.ProfileId == nil || strings.EqualFold(mode.Id, *sel.ProfileId) })
		if i < 0 {
			return nil, failure(connect.CodeInvalidArgument)
		}
		mode := p.Modes[i]
		out.Profiles = append(out.Profiles, mode.Id)
		pair := readings(mode)
		if basis.Mode != "" && pair.Basis != basis || !pair.Complete() {
			out.Omission = "Modes, precision, sparsity, scope or benchmark protocols differ or are unknown."
			out.CostOmission = out.Omission
		}
		basis = pair.Basis
		if value, ok := pair.Efficiency(); ok {
			out.Efficiencies = append(out.Efficiencies, value)
		} else if out.Omission == "" {
			out.Omission = "Matching typical power is missing, ambiguous or zero."
		}
		if p.Price == nil || pair.FPS == nil || pair.FPS.Sign() == 0 {
			out.CostOmission = "A fresh offer and positive aligned FPS are required."
		} else {
			out.Costs = append(out.Costs, new(big.Rat).Quo(number(p.Price.Amount), pair.FPS).FloatString(4))
		}
	}
	if out.Omission != "" {
		out.Efficiencies = nil
	}
	if out.CostOmission != "" {
		out.Costs = nil
	}
	return connect.NewResponse(out), nil
}
