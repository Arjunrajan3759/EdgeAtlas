package domain

import (
	"encoding/json"
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"time"
)

var clock8 = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func src(path string) Source {
	return Source{"https://fixture.invalid/" + path, "Worksheet", "2026-12-01", path}
}
func reading(id, unit, value string) Fact {
	f := Fact{Source: src(unit), Kind: "measurement", Profile: id, Unit: unit, Value: value, Scope: "board", Basis: "measured", Statistic: "throughput", Precision: "INT8", Sparsity: "dense", Method: "steady", Workload: "model-v1", Model: "model"}
	if unit == "TOPS" {
		f.Basis = "advertised"
		f.Statistic = "peak"
		f.Workload = ""
	}
	if unit == "W" {
		f.Statistic = "typical"
	}
	return f
}
func worksheet() Input {
	in := Input{At: clock8, Release: "fixture-v1", Request: Request{Version: 1, Country: "IN", Currency: "INR", Bundle: "board", Scope: "board", Pool: "ram", Unit: "FPS", Page: 1, Size: 20, Weights: [5]float64{60, 0, 40}}}
	for i, id := range []string{"A", "B", "C"} {
		offer := Offer{ID: id, Country: "IN", Currency: "INR", Bundle: "board", Observed: clock8.Add(-720 * time.Hour), Price: []string{"20000", "30000", "40000"}[i], Stock: true, Source: src("offer")}
		c := Candidate{ID: id, Revision: id + "1", Model: id, Source: src(id), Host: "false", Lifecycle: "active", Modes: []Mode{{"a", "base"}}, Offers: []Offer{offer}, Facts: []Fact{reading("a", "FPS", []string{"30", "50", "60"}[i]), {Source: src("host")}}}
		in.Candidates = append(in.Candidates, c)
	}
	return in
}
func audit(t *testing.T, in Input) Report {
	t.Helper()
	result, err := Evaluate(in)
	if err != nil {
		t.Fatal(err)
	}
	return result
}
func truth(t *testing.T, in Input, expected string) Result {
	t.Helper()
	out := audit(t, in)
	for _, g := range out.Groups {
		if g.Total > 0 {
			if g.Status != expected || g.Total != 1 {
				t.Fatalf("wanted %s got %+v", expected, g)
			}
			return g.Items[0]
		}
	}
	t.Fatal("lost candidate")
	return Result{}
}
func TestGolden(t *testing.T) {
	for _, tc := range []struct {
		cap, order string
		points     []string
	}{{"", "BCA", []string{"60", "60", "40"}}, {"30000", "BA", []string{"60", "40"}}} {
		in := worksheet()
		in.Request.Budget = tc.cap
		for _, size := range []int{20, 1} {
			in.Request.Size = size
			var order string
			for page := 1; page <= (len(tc.order)+size-1)/size; page++ {
				in.Request.Page = page
				g := audit(t, in).Groups[0]
				if g.Total != len(tc.order) {
					t.Fatal(g.Total)
				}
				for _, row := range g.Items {
					if row.Score.RatString() != tc.points[len(order)] {
						t.Fatal(row.Score)
					}
					t.Log(tc.cap, size, page, row.Candidate.ID, row.Metrics[0].Points, row.Metrics[2].Points, row.Score)
					order += row.Candidate.ID
				}
			}
			if order != tc.order {
				t.Fatal(order)
			}
		}
	}
}
func single() Input { in := worksheet(); in.Candidates = in.Candidates[:1]; return in }
func addMode(c *Candidate, id, speed, watts string) {
	c.Modes = append(c.Modes, Mode{id, id})
	w := reading(id, "W", watts)
	w.Basis = "enforced"
	w.Statistic = "cap"
	c.Facts = append(c.Facts, reading(id, "TOPS", speed), w)
}
func TestModeTruth(t *testing.T) {
	in := single()
	r := &in.Request
	r.Unit = "TOPS"
	r.MinimumSpeed = "30"
	r.MaximumWatts = "15"
	c := &in.Candidates[0]
	c.Modes = nil
	c.Facts = nil
	addMode(c, "y", "15", "10")
	addMode(c, "z", "40", "25")
	truth(t, in, Excluded)
	addMode(c, "x", "30", "15")
	if truth(t, in, Confirmed).ProfileID != "x" {
		t.Fatal("boundary")
	}
	addMode(c, "w", "31", "15")
	if truth(t, in, Confirmed).ProfileID != "w" {
		t.Fatal("best")
	}
	addMode(c, "b", "31", "15")
	if truth(t, in, Confirmed).ProfileID != "b" {
		t.Fatal("ID tie")
	}
}
func TestEvidence(t *testing.T) {
	in := single()
	r := &in.Request
	r.MinimumSpeed = "40"
	r.MaximumWatts = "15"
	c := &in.Candidates[0]
	truth(t, in, Excluded)
	c.Modes = append(c.Modes, Mode{"b", "other"})
	truth(t, in, Unknown)
	c.Modes = nil
	truth(t, in, Unknown)
	in = single()
	in.Request.Host = "Pi"
	in.Request.Connector = "M.2"
	in.Request.Protocol = "PCIe"
	c = &in.Candidates[0]
	truth(t, in, Unknown) // No support evidence even though the device is standalone.
	c.Host = "true"
	truth(t, in, Unknown)
	c.Facts = append(c.Facts, Fact{Source: src("host"), Host: "Pi", Connector: "M.2", Protocol: "PCIe", Relation: "supported"})
	truth(t, in, Confirmed)
	c.Facts[2].Relation = "incompatible"
	truth(t, in, Excluded)
	in = single()
	in.Request.MaximumWatts = "15"
	in.Candidates[0].Facts = append(in.Candidates[0].Facts, reading("a", "W", "10"))
	truth(t, in, Unknown)
	in = single()
	in.Request.Budget = "20000"
	truth(t, in, Confirmed)
	for _, age := range []time.Duration{720*time.Hour + time.Second, -time.Second} {
		in.Candidates[0].Offers[0].Observed = clock8.Add(-age)
		truth(t, in, Unknown)
	}
}
func TestCompatibility(t *testing.T) {
	in := single()
	in.Request.Standalone = true
	in.Candidates[0].Host = "true"
	truth(t, in, Excluded)
	in = single()
	in.Request.Native = []string{"Runtime"}
	in.Candidates[0].Facts = append(in.Candidates[0].Facts, Fact{Source: src("sw"), Package: "runtime", Support: "conversion", Conversion: "converter"})
	truth(t, in, Excluded)
	in.Request.Native = nil
	in.Request.Preferred = []string{"Runtime"}
	in.Request.AllowConversion = true
	if truth(t, in, Confirmed).Metrics[4].Value.RatString() != "1/2" {
		t.Fatal("conversion")
	}
	in = worksheet()
	in.Candidates = in.Candidates[:2]
	in.Request.Unit = "TOPS"
	in.Request.MinimumSpeed = "20"
	for i, v := range []string{"13", "26"} {
		in.Candidates[i].Facts[0] = reading("a", "TOPS", v)
	}
	out := audit(t, in)
	if out.Groups[0].Total != 1 || out.Groups[0].Items[0].Candidate.ID != "B" || out.Groups[2].Total != 1 {
		t.Fatal(out)
	}
}
func TestCoverage(t *testing.T) {
	in := worksheet()
	for _, w := range []float64{-1, 101, 0, math.NaN(), math.Inf(1), math.Inf(-1)} {
		in.Request.Weights = [5]float64{w}
		if _, err := Evaluate(in); err == nil {
			t.Fatal(w)
		}
	}
	in.Request.Weights = [5]float64{30, 25, 20, 15, 10}
	in.Request.MinimumPrice = "2"
	in.Request.Budget = "1"
	if _, err := Evaluate(in); err == nil {
		t.Fatal("empty range")
	}
	in.Request.MinimumPrice = ""
	in.Request.Budget = ""
	out := audit(t, in)
	if out.Criteria[0].Share.RatString() != "3/5" || out.Criteria[2].Share.RatString() != "2/5" {
		t.Fatal(out)
	}
	in.Candidates[1].Facts = nil
	out = audit(t, in)
	if out.Criteria[0].Share != nil || out.Criteria[2].Share.RatString() != "1" {
		t.Fatal(out)
	}
	in = worksheet()
	in.Request.Weights = [5]float64{1}
	if audit(t, in).Groups[0].Items[0].Score.RatString() != "100" {
		t.Fatal("single")
	}
	for i := range in.Candidates {
		in.Candidates[i].Facts[0].Value = "30"
		in.Candidates[i].Facts = append(in.Candidates[i].Facts, reading("a", "W", "0"))
	}
	in.Request.Weights = [5]float64{1, 1}
	for i, row := range audit(t, in).Groups[0].Items {
		if row.Score != nil || row.Metrics[1].Value != nil || row.Candidate.ID != in.Candidates[i].ID {
			t.Fatal(row)
		}
	}
}
func TestReplay(t *testing.T) {
	in := worksheet()
	for i := range in.Candidates {
		c := &in.Candidates[i]
		c.Modes = append(c.Modes, Mode{"b", "alternate"})
		f := c.Facts[0]
		f.Profile = "b"
		c.Facts = append(c.Facts, f)
	}
	expected := audit(t, in).Groups[0].Items
	rng := rand.New(rand.NewSource(20261223))
	for n := 0; n < 160; n++ {
		rng.Shuffle(3, func(i, j int) { in.Candidates[i], in.Candidates[j] = in.Candidates[j], in.Candidates[i] })
		for i := range in.Candidates {
			c := &in.Candidates[i]
			o := c.Offers[0]
			c.Offers = []Offer{o, o}
			rng.Shuffle(len(c.Modes), func(i, j int) { c.Modes[i], c.Modes[j] = c.Modes[j], c.Modes[i] })
		}
		in.Request.Size = 1 + rng.Intn(4)
		index := 0
		for page := 1; page <= (3+in.Request.Size-1)/in.Request.Size; page++ {
			in.Request.Page = page
			data, err := json.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			var restored Input
			if json.Unmarshal(data, &restored) != nil {
				t.Fatal("decode")
			}
			out := audit(t, restored)
			if !reflect.DeepEqual(out, audit(t, in)) {
				t.Fatal("replay drift")
			}
			for _, v := range out.Groups[0].Items {
				want := expected[index]
				index++
				if v.ProfileID != "a" || v.Candidate.ID != want.Candidate.ID || v.Score.Cmp(want.Score) != 0 || !reflect.DeepEqual(v.Assessments, want.Assessments) || v.Advantage != want.Advantage || v.TradeOff != want.TradeOff {
					t.Fatal(n, v)
				}
				sum := new(big.Rat)
				for _, m := range v.Metrics {
					if m.Points != nil {
						sum.Add(sum, m.Points)
					}
				}
				if v.Score.Cmp(sum) != 0 || sum.Sign() < 0 || sum.Cmp(count(100)) > 0 {
					t.Fatal(sum)
				}
			}
		}
		if index != 3 {
			t.Fatal(index)
		}
	}
	t.Log("160 permutations, seed 20261223, page sizes 1–4, exact scores and replay")
}
func TestExplanations(t *testing.T) {
	in := worksheet()
	in.Request.MinimumSpeed = "100"
	if audit(t, in).Groups[2].Total != 3 {
		t.Fatal("silent change")
	}
	in.Request.MinimumSpeed = "60"
	out := audit(t, in)
	if out.Groups[0].Total != 1 || out.Groups[0].Items[0].Score != nil || out.Groups[2].Items[0].Assessments[0].Checks[1].Sources[0].URL != src("FPS").URL {
		t.Fatal(out)
	}
	in = worksheet()
	in.Candidates[0].Facts[0].Precision = "FP16"
	if !strings.Contains(audit(t, in).Criteria[0].Reason, "Incompatible") {
		t.Fatal("mixed precision")
	}
	in = worksheet()
	out = audit(t, in)
	if out.Groups[0].Items[1].Advantage == "" || out.Groups[0].Items[1].TradeOff == "" {
		t.Fatal("trade-off")
	}
}
func TestTiming(t *testing.T) {
	in := worksheet()
	start := time.Now()
	for i := 0; i < 1000; i++ {
		audit(t, in)
	}
	t.Log("1000 pure three-variant evaluations", time.Since(start))
}

func TestMixedAndMissing(t *testing.T) {
	in := worksheet()
	in.Candidates[0].Facts = nil
	in.Candidates[1].Facts[0].Precision = "FP16"
	for i := 0; i < 3; i++ {
		c := audit(t, in).Criteria[0]
		if c.Share != nil || c.Reason != "Incompatible measurement protocols and missing evidence on other confirmed profiles" {
			t.Fatal(c)
		}
		in.Candidates = append(in.Candidates[1:], in.Candidates[0])
	}
}
