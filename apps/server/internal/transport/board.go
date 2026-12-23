package transport

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/db"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
)

const layout = "maker,family,model,part,category,host,lifecycle,profile,compatibility,ai,value,unit,scope,url,title,section,retrieved,lifecycle_url,lifecycle_date,compatibility_url,compatibility_date,other_value,other_url,other_date,seller,amount,country,currency,stock,observed,offer_url,bundle"

var decimal = regexp.MustCompile(`^[0-9]{1,16}(\.[0-9]{1,4})?$`)
var metric = regexp.MustCompile(`^[0-9]{1,20}(\.[0-9]{1,10})?$`)
var marketCode = regexp.MustCompile("^[A-Z]{2}$")
var currencyCode = regexp.MustCompile("^[A-Z]{3}$")

func sourceOK(raw, date string, now time.Time) bool {
	u, e := url.Parse(raw)
	t, err := time.Parse(time.RFC3339, date)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && err == nil && !t.After(now) && strings.HasSuffix(date, "Z")
}
func boardIssues(b *v1.Board, now time.Time) []string {
	var issues []string
	require := func(ok bool, msg string) {
		if !ok {
			issues = append(issues, msg)
		}
	}
	for _, x := range []struct{ name, value string }{{"manufacturer", b.Maker}, {"family", b.Family}, {"model", b.Model}, {"AI capability", b.Ai}, {"profile", b.Profile}, {"title", b.Title}, {"section", b.Section}} {
		require(x.value != "", "missing "+x.name)
	}
	require(slices.Contains([]string{"sbc", "kit", "module", "accelerator", "system"}, b.Category), "invalid class")
	require(b.Host == "true" || b.Host == "false", "explicit host requirement needed")
	require(b.Host != "true" || b.Compatibility != "", "identify required host")
	require(slices.Contains([]string{"active", "discontinued", "unknown"}, b.Lifecycle), "invalid lifecycle")
	require(sourceOK(b.Url, b.Retrieved, now), "invalid or future manufacturer source")
	if b.LifecycleUrl+b.LifecycleDate != "" {
		require(sourceOK(b.LifecycleUrl, b.LifecycleDate, now), "invalid lifecycle source")
	}
	if b.CompatibilityUrl+b.CompatibilityDate != "" {
		require(sourceOK(b.CompatibilityUrl, b.CompatibilityDate, now), "invalid compatibility source")
	}
	if b.Value+b.Unit+b.Scope+b.OtherUrl+b.OtherValue+b.OtherDate != "" {
		require(metric.MatchString(b.Value), "invalid advertised peak")
		require(b.Unit == "TOPS", "unsupported unit (expected TOPS)")
		require(slices.Contains([]string{"chip", "board", "system"}, b.Scope), "specify measurement scope")
	}
	if b.OtherValue+b.OtherUrl+b.OtherDate != "" {
		require(metric.MatchString(b.OtherValue) && b.OtherValue != b.Value && sourceOK(b.OtherUrl, b.OtherDate, now) && b.Url != b.OtherUrl, "invalid conflicting ai.peak evidence")
	}
	if b.Seller+b.Country+b.Currency+b.Stock+b.Observed+b.OfferUrl+b.Amount+b.Bundle != "" {
		require(decimal.MatchString(b.Amount) && b.Seller != "" && b.Bundle != "", "incomplete offer or invalid amount")
		require(marketCode.MatchString(b.Country) && currencyCode.MatchString(b.Currency), "invalid market or currency")
		require(slices.Contains([]string{"in", "out", "unknown"}, b.Stock), "invalid stock")
		require(sourceOK(b.OfferUrl, b.Observed, now), "invalid or future offer")
	}
	return issues
}
func cleanBoard(b *v1.Board) error {
	if b == nil {
		return failure(connect.CodeInvalidArgument)
	}
	m := b.ProtoReflect()
	fs := m.Descriptor().Fields()
	for i := 0; i < fs.Len(); i++ {
		v := m.Get(fs.Get(i)).String()
		if len(v) > 1024 || strings.ContainsAny(v, "\x00\r\n") || strings.Join(strings.Fields(v), " ") != v {
			return failure(connect.CodeInvalidArgument)
		}
	}
	return nil
}
func parseImport(raw string, existing []db.DuplicateBoardRow, now time.Time) ([]*v1.Board, []string, error) {
	if len(raw) > 2<<20 {
		return nil, nil, failure(connect.CodeResourceExhausted)
	}
	invalid := failure(connect.CodeInvalidArgument)
	if strings.ContainsRune(raw, 0) {
		return nil, nil, invalid
	}
	reader := csv.NewReader(strings.NewReader(raw))
	header, e := reader.Read()
	if e != nil || !slices.Equal(header, strings.Split(layout, ",")) {
		return nil, []string{"Incorrect CSV header"}, nil
	}
	seen := map[string]bool{}
	mark := func(maker, model, part string) bool {
		key := strings.ToLower(maker) + "\x00"
		edition := key + "model:" + strings.ToLower(model)
		p := key + "part:" + strings.ToLower(part)
		dup := seen[edition] || part != "" && seen[p]
		seen[edition] = true
		if part != "" {
			seen[p] = true
		}
		return dup
	}
	for _, r := range existing {
		mark(r.Name, r.Edition, r.Part)
	}
	var rows []*v1.Board
	var issues []string
	for n := 1; ; n++ {
		fields, err := reader.Read()
		if err == io.EOF {
			break
		}
		if n > 500 {
			return nil, nil, failure(connect.CodeResourceExhausted)
		}
		if err != nil {
			issues = append(issues, fmt.Sprintf("Row %d: invalid CSV or column count", n+1))
			continue
		}
		values := map[string]string{}
		for i, v := range fields {
			values[header[i]] = strings.TrimSpace(v)
		}
		data, _ := json.Marshal(values)
		b := new(v1.Board)
		if json.Unmarshal(data, b) != nil || cleanBoard(b) != nil {
			issues = append(issues, fmt.Sprintf("Row %d: invalid field size or whitespace", n+1))
			continue
		}
		if mark(b.Maker, b.Model, b.Part) {
			issues = append(issues, fmt.Sprintf("Row %d: duplicate model or part identity", n+1))
		}
		for _, reason := range boardIssues(b, now) {
			issues = append(issues, fmt.Sprintf("Row %d: %s", n+1, reason))
		}
		rows = append(rows, b)
	}
	if len(rows) == 0 && len(issues) == 0 {
		issues = append(issues, "No records")
	}
	return rows, issues, nil
}
func fresh(at, now time.Time) bool { return !at.After(now) && !at.Before(now.Add(-720*time.Hour)) }
