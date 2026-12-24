package domain

import (
	"cmp"
	"errors"
	"math"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	Confirmed = "Confirmed"
	Unknown   = "Unverified"
	Excluded  = "Excluded"
)

var names = [5]string{"Performance", "Efficiency", "Affordability", "Memory", "Software fit"}

type Request struct {
	Version                                                                                        uint32
	Country, Currency, Bundle, MinimumPrice, Budget, MinimumSpeed, Unit, Scope, MaximumWatts, Pool string
	MinimumBytes                                                                                   *uint64
	Standalone, AllowConversion, IncludeDiscontinued                                               bool
	Host, Connector, Protocol, Precision, Sparsity, Workload                                       string
	Interfaces, Native, Preferred                                                                  []string
	Weights                                                                                        [5]float64
	Page, Size                                                                                     int
}
type Source struct{ URL, Title, Date, Path string }
type Fact struct {
	Source
	Profile, Kind, Pool, Bytes, Package, Support, Conversion, Port, Host, Relation, Connector, Protocol string
	Quantity                                                                                            *int
	Unit, Value, Scope, Statistic, Basis, Precision, Sparsity, Method, Workload, Model                  string
}
type Offer struct {
	ID, Country, Currency, Bundle, Price string
	Observed                             time.Time
	Stock                                bool
	Source                               Source
}
type Mode struct{ ID, Name string }
type Candidate struct {
	ID, Revision, Maker, Model, Host, Lifecycle string
	Source                                      Source
	Modes                                       []Mode
	Facts                                       []Fact
	Offers                                      []Offer
}
type Input struct {
	At         time.Time
	Release    string
	Request    Request
	Candidates []Candidate
}
type Check struct {
	Requirement, Status, Detail string
	Sources                     []Source
}
type Assessment struct {
	Mode
	Status string
	Checks []Check
}
type Metric struct {
	Value   *big.Rat
	Label   string
	Sources []Source
	Key     Basis
	Points  *big.Rat
}
type Result struct {
	Candidate                                     *Candidate
	Status, ProfileID, Advantage, TradeOff, Basis string
	Assessments                                   []Assessment
	Metrics                                       [5]Metric
	Score                                         *big.Rat
}
type Criterion struct {
	Name, Reason     string
	Low, High, Share *big.Rat
}
type Group struct {
	Status string
	Total  int
	Items  []Result
}
type Report struct {
	Criteria [5]Criterion
	Groups   []Group
}

func rat(v string) *big.Rat { r, _ := new(big.Rat).SetString(v); return r }
func count(n int) *big.Rat  { return big.NewRat(int64(n), 1) }

var amount = regexp.MustCompile(`^[0-9]{1,20}(\.[0-9]{1,10})?$`)
var country = regexp.MustCompile(`^[A-Z]{2}$`)
var currency = regexp.MustCompile(`^[A-Z]{3}$`)

func (r Request) Valid() bool {
	if r.Version != 1 || r.Page < 1 || r.Page > 1000000 || r.Size < 1 || r.Size > 100 || !country.MatchString(r.Country) || !currency.MatchString(r.Currency) || !slices.Contains([]string{"board", "chip", "system"}, r.Scope) || !slices.Contains([]string{"FPS", "TOPS"}, r.Unit) {
		return false
	}
	if r.Host != "" && (r.Standalone || r.Protocol == "" || r.Connector == "") || r.Host == "" && (r.Protocol != "" || r.Connector != "") {
		return false
	}
	for _, s := range []string{r.Bundle, r.Pool, r.Host, r.Protocol, r.Connector, r.Precision, r.Sparsity, r.Workload} {
		if len(s) > 100 || strings.TrimSpace(s) != s || strings.ContainsRune(s, 0) {
			return false
		}
	}
	for _, values := range [][]string{r.Interfaces, r.Native, r.Preferred} {
		if len(values) > 24 {
			return false
		}
		seen := map[string]bool{}
		for _, v := range values {
			key := strings.ToLower(v)
			if strings.TrimSpace(v) == "" || strings.TrimSpace(v) != v || len(v) > 100 || seen[key] {
				return false
			}
			seen[key] = true
		}
	}
	for _, s := range []string{r.MinimumSpeed, r.MaximumWatts, r.MinimumPrice, r.Budget} {
		if s != "" && !amount.MatchString(s) {
			return false
		}
	}
	if r.MinimumPrice != "" && r.Budget != "" && rat(r.MinimumPrice).Cmp(rat(r.Budget)) > 0 {
		return false
	}
	positive := false
	for _, w := range r.Weights {
		if math.IsNaN(w) || math.IsInf(w, 0) || w < 0 || w > 100 {
			return false
		}
		positive = positive || w > 0
	}
	return positive
}

// Duplicate observations cannot inflate a score. Match the SQL winner order.
func offerAt(in Input, c *Candidate) *Offer {
	r := in.Request
	var best *Offer
	for i := range c.Offers {
		o := &c.Offers[i]
		if !o.Stock || o.Source.URL == "" || o.Country != r.Country || o.Currency != r.Currency || o.Bundle != r.Bundle || o.Observed.After(in.At) || in.At.Sub(o.Observed) > 720*time.Hour || !amount.MatchString(o.Price) {
			continue
		}
		if best != nil {
			diff := rat(o.Price).Cmp(rat(best.Price))
			if diff > 0 || diff == 0 && (o.Observed.Before(best.Observed) || o.Observed.Equal(best.Observed) && o.ID >= best.ID) {
				continue
			}
		}
		best = o
	}
	return best
}
func (a *Assessment) check(name, status, detail string, refs ...Source) {
	a.Checks = append(a.Checks, Check{name, status, detail, refs})
	if status == Excluded || status == Unknown && a.Status == Confirmed {
		a.Status = status
	}
}
func verdict(ok bool) string {
	if ok {
		return Confirmed
	}
	return Excluded
}
func (a *Assessment) limit(label string, m Metric, limit string, minimum bool) {
	if limit == "" {
		return
	}
	op := " ≤ "
	if minimum {
		op = " ≥ "
	}
	name := label + op + limit
	if m.Value == nil {
		a.check(name, Unknown, cmp.Or(m.Label, "No verified "+label), m.Sources...)
		return
	}
	d := m.Value.Cmp(rat(limit))
	a.check(name, verdict(d == 0 || (d > 0) == minimum), m.Label, m.Sources...)
}
func equal(a, b string) bool { return strings.EqualFold(a, b) }
func (r Request) shared(c *Candidate, o *Offer) (Assessment, Metric) {
	a := Assessment{Status: Confirmed}
	a.check("Publication", verdict(c.Lifecycle != "discontinued" || r.IncludeDiscontinued), "Published · lifecycle "+c.Lifecycle, c.Source)
	var price Metric
	if o != nil {
		price = Metric{Value: rat(o.Price), Label: r.Currency + " " + o.Price + " · " + r.Bundle, Sources: []Source{o.Source}}
	} else {
		price.Label = "No fresh in-stock offer for " + r.Country + " / " + r.Currency + " / " + r.Bundle
	}
	a.limit("Price", price, r.MinimumPrice, true)
	a.limit("Price", price, r.Budget, false)
	return a, price
}
func compatibility(r Request, c *Candidate, facts []Fact, a *Assessment) Metric {
	if r.Standalone || r.Host != "" {
		state, note := Unknown, "Host requirement not documented"
		var refs []Source
		for _, f := range facts {
			if f.Path == "host" {
				refs = append(refs, f.Source)
				if c.Host == "false" {
					state, note = Confirmed, "Standalone"
				} else if c.Host == "true" {
					if r.Standalone {
						state, note = Excluded, "External host required"
					} else {
						note = "Connector, protocol or host support unverified"
					}
				}
			}
		}
		if r.Host != "" {
			// Standalone capability does not establish compatibility with a named host.
			state, note = Unknown, "Missing connector, protocol or support evidence for "+r.Host
			for _, f := range facts {
				if equal(f.Host, r.Host) && f.Host != "" {
					refs = append(refs, f.Source)
					if f.Relation == "incompatible" {
						state, note = Excluded, "Explicitly incompatible with "+r.Host
						break
					}
					if f.Relation == "supported" && equal(f.Connector, r.Connector) && equal(f.Protocol, r.Protocol) {
						state, note = Confirmed, r.Host+" · "+f.Connector+" / "+f.Protocol
					}
				}
			}
		}
		a.check("Host", state, note, refs...)
	}
	for _, port := range r.Interfaces {
		status, note := Unknown, "No documented interface"
		var refs []Source
		for _, f := range facts {
			if equal(port, f.Port) {
				refs = append(refs, f.Source)
				if f.Quantity != nil && *f.Quantity == 0 {
					status, note = Excluded, "Quantity zero"
					continue
				}
				status, note = Confirmed, "Documented interface"
				break
			}
		}
		a.check(port, status, note, refs...)
	}
	support := func(name string) (string, []Source) {
		var state string
		var refs []Source
		for _, f := range facts {
			if equal(name, f.Package) {
				refs = append(refs, f.Source)
				if state != "" && state != f.Support {
					return "unknown", refs
				}
				state = f.Support
			}
		}
		return cmp.Or(state, "unknown"), refs
	}
	for _, name := range r.Native {
		s, refs := support(name)
		status := Unknown
		if s == "native" || s == "conversion" || s == "unsupported" {
			status = verdict(s == "native")
		}
		a.check("Native "+name, status, s, refs...)
	}
	if len(r.Preferred) == 0 {
		return Metric{Label: "No optional software requested"}
	}
	sum := 0
	var refs []Source
	var details []string
	for _, name := range r.Preferred {
		state, sources := support(name)
		refs = append(refs, sources...)
		details = append(details, name+" "+state)
		switch state {
		case "native":
			sum += 2
		case "conversion":
			if r.AllowConversion {
				sum++
			}
		case "unsupported":
		default:
			return Metric{Label: "Missing support for " + name, Sources: refs}
		}
	}
	fit := big.NewRat(int64(sum), int64(2*len(r.Preferred)))
	return Metric{Value: fit, Label: fit.RatString() + " · " + strings.Join(details, ", "), Sources: refs}
}
func measurement(f Fact) Basis {
	return Basis{Scope: f.Scope, Precision: f.Precision, Sparsity: f.Sparsity, Method: f.Method, Workload: f.Workload}
}
func metrics(r Request, mode Mode, facts []Fact, a *Assessment, price, fit Metric) [5]Metric {
	var memory, speed, cap, eff Metric
	var speeds, watts, caps, mem []Fact
	for _, f := range facts {
		if f.Kind == "memory" && equal(f.Pool, r.Pool) && amount.MatchString(f.Bytes) {
			mem = append(mem, f)
		}
		if f.Kind != "measurement" || f.Scope != r.Scope || !amount.MatchString(f.Value) || mode.ID == "" {
			continue
		}
		if f.Unit == "W" {
			if f.Basis == "enforced" && f.Statistic == "cap" {
				caps = append(caps, f)
			}
			if f.Basis == "measured" && f.Statistic == "typical" {
				watts = append(watts, f)
			}
			continue
		}
		if f.Unit != r.Unit || r.Precision != "" && !equal(f.Precision, r.Precision) || r.Sparsity != "" && !equal(f.Sparsity, r.Sparsity) || r.Workload != "" && !equal(f.Model, r.Workload) {
			continue
		}
		if f.Unit == "FPS" && (f.Basis != "measured" || f.Statistic != "throughput") || f.Unit == "TOPS" && (f.Basis != "advertised" || f.Statistic != "peak") {
			continue
		}
		speeds = append(speeds, f)
	}
	if len(mem) == 1 {
		f := mem[0]
		memory = Metric{Value: rat(f.Bytes), Label: f.Bytes + " bytes · " + r.Pool, Sources: []Source{f.Source}}
	}
	if r.MinimumBytes != nil {
		a.limit(r.Pool+" bytes", memory, strconv.FormatUint(*r.MinimumBytes, 10), true)
	}
	if len(caps) == 1 {
		f := caps[0]
		cap = Metric{Value: rat(f.Value), Label: f.Value + " W enforced", Sources: []Source{f.Source}}
	} else {
		cap.Label = "Missing unique enforced upper bound at " + r.Scope + " scope. Typical draw cannot prove a cap."
	}
	a.limit("Power cap W", cap, r.MaximumWatts, false)
	speed.Label = "No single comparable " + r.Unit + " reading for " + r.Scope
	if len(speeds) == 1 {
		f := speeds[0]
		key := measurement(f)
		speed = Metric{Label: strings.Join([]string{f.Value, f.Unit, f.Scope, f.Basis, f.Statistic, f.Precision, f.Sparsity, f.Model, f.Method}, " "), Sources: []Source{f.Source}, Key: key}
		if f.Precision != "" && f.Sparsity != "" && f.Method != "" && (r.Unit == "TOPS" || f.Workload != "") {
			speed.Value = rat(f.Value)
		} else {
			speed.Label += " · incomplete precision, sparsity or protocol"
		}
		if f.Basis == "measured" && speed.Value != nil {
			aligned := slices.DeleteFunc(watts, func(w Fact) bool { return measurement(w) != key })
			if len(aligned) == 1 && rat(aligned[0].Value).Sign() > 0 {
				w := aligned[0]
				v := new(big.Rat).Quo(speed.Value, rat(w.Value))
				eff = Metric{Value: v, Label: v.RatString() + " FPS/W · " + w.Value + " W", Key: key, Sources: []Source{f.Source, w.Source}}
			}
		}
	}
	a.limit(r.Unit+" throughput", speed, r.MinimumSpeed, true)
	return [5]Metric{speed, eff, price, memory, fit}
}

// Bounds and weights are global, including eligible alternatives that may
// later lose to another mode of the same board.
func normalize(rows []*Result, weights [5]float64) [5]Criterion {
	var criteria [5]Criterion
	total := count(0)
	for i, name := range names {
		c := &criteria[i]
		c.Name = name
		if weights[i] == 0 {
			c.Reason = "Weight is zero"
			continue
		}
		if len(rows) == 0 {
			c.Reason = "No confirmed profiles"
			continue
		}
		// Examine all known bases even if a different profile lacks the metric.
		// The explanation must not depend on the order returned by PostgreSQL.
		var basis Basis
		missing, mixed := false, false
		for _, row := range rows {
			m := row.Metrics[i]
			if m.Value == nil {
				missing = true
				continue
			}
			if c.Low == nil {
				basis = m.Key
			} else if basis != m.Key {
				mixed = true
			}
			if c.Low == nil || m.Value.Cmp(c.Low) < 0 {
				c.Low = m.Value
			}
			if c.High == nil || m.Value.Cmp(c.High) > 0 {
				c.High = m.Value
			}
		}
		if mixed {
			c.Reason = "Incompatible measurement protocols"
		}
		if missing {
			if mixed {
				c.Reason += " and missing evidence on other confirmed profiles"
			} else {
				c.Reason = "Missing or ambiguous evidence on a confirmed profile"
			}
		}
		if c.Reason != "" {
			c.Low, c.High = nil, nil
			continue
		}
		if c.Low.Cmp(c.High) == 0 {
			c.Reason = "Constant across confirmed profiles"
			continue
		}
		c.Share = rat(strconv.FormatFloat(weights[i], 'g', -1, 64))
		total.Add(total, c.Share)
	}
	for i := range criteria {
		c := &criteria[i]
		if c.Share == nil {
			continue
		}
		c.Share.Quo(c.Share, total)
		width := new(big.Rat).Sub(c.High, c.Low)
		for _, row := range rows {
			m := &row.Metrics[i]
			delta := new(big.Rat).Sub(m.Value, c.Low)
			if i == 2 {
				delta.Sub(width, delta)
			}
			if delta.Cmp(width) == 0 && row.Advantage == "" {
				row.Advantage = "Best observed " + c.Name + " · " + m.Label
			}
			if delta.Cmp(width) < 0 && row.TradeOff == "" {
				row.TradeOff = c.Name + " trails the best confirmed profile · " + m.Label
			}
			m.Points = new(big.Rat).Quo(delta, width)
			m.Points.Mul(m.Points, c.Share).Mul(m.Points, count(100))
			if row.Score == nil {
				row.Score = count(0)
			}
			row.Score.Add(row.Score, m.Points)
		}
	}
	for _, row := range rows {
		if row.Advantage != "" {
			continue
		}
		for i, m := range row.Metrics {
			if m.Points != nil && m.Points.Sign() > 0 {
				row.Advantage = criteria[i].Name + " improves on the weakest confirmed value · " + m.Label
				break
			}
		}
	}
	return criteria
}

func Evaluate(in Input) (Report, error) {
	r := in.Request
	if !r.Valid() || in.At.IsZero() || in.Release == "" && len(in.Candidates) > 0 {
		return Report{}, errors.New("invalid scoring input")
	}
	var eligible []*Result
	type choice struct {
		summary Result
		options []*Result
	}
	choices := make([]choice, len(in.Candidates))
	seen := map[string]bool{}
	for i := range in.Candidates {
		candidate := in.Candidates[i]
		c := &candidate
		if c.ID == "" || seen[c.ID] {
			return Report{}, errors.New("duplicate or empty variant")
		}
		seen[c.ID] = true
		shared, price := r.shared(c, offerAt(in, c))
		modes := slices.Clone(c.Modes)
		if len(modes) == 0 {
			modes = []Mode{{Name: "Unknown mode"}}
		}
		slices.SortFunc(modes, func(a, b Mode) int { return strings.Compare(a.ID, b.ID) })
		v := &choices[i]
		v.summary = Result{Candidate: c, Status: Excluded}
		for _, mode := range modes {
			a := Assessment{Mode: mode, Status: shared.Status, Checks: slices.Clone(shared.Checks)}
			var facts []Fact
			for _, f := range c.Facts {
				if f.URL != "" && (f.Profile == "" || f.Profile == mode.ID) && (f.Kind != "measurement" || f.Profile != "") {
					facts = append(facts, f)
				}
			}
			fit := compatibility(r, c, facts, &a)
			values := metrics(r, mode, facts, &a, price, fit)
			v.summary.Assessments = append(v.summary.Assessments, a)
			if a.Status == Unknown && v.summary.Status == Excluded {
				v.summary.Status = Unknown
			}
			if a.Status != Confirmed {
				continue
			}
			row := &Result{Candidate: c, Status: Confirmed, ProfileID: mode.ID, Metrics: values, Basis: values[0].Key.Workload}
			eligible = append(eligible, row)
			v.options = append(v.options, row)
		}
	}
	out := Report{Criteria: normalize(eligible, r.Weights), Groups: []Group{{Status: Confirmed}, {Status: Unknown}, {Status: Excluded}}}
	for _, v := range choices {
		row := v.summary
		if len(v.options) > 0 {
			best := v.options[0]
			for _, alt := range v.options[1:] {
				if alt.Score != nil && alt.Score.Cmp(best.Score) > 0 {
					best = alt
				}
			}
			row = *best
			row.Assessments = v.summary.Assessments
		}
		for j := range out.Groups {
			g := &out.Groups[j]
			if g.Status == row.Status {
				g.Items = append(g.Items, row)
			}
		}
	}
	for i := range out.Groups {
		g := &out.Groups[i]
		slices.SortFunc(g.Items, func(a, b Result) int {
			if a.Score != nil {
				if n := b.Score.Cmp(a.Score); n != 0 {
					return n
				}
			} else if n := strings.Compare(a.Candidate.Model, b.Candidate.Model); n != 0 {
				return n
			}
			return strings.Compare(a.Candidate.ID, b.Candidate.ID)
		})
		g.Total = len(g.Items)
		start := min(g.Total, (r.Page-1)*r.Size)
		g.Items = g.Items[start:min(start+r.Size, g.Total)]
	}
	return out, nil
}
