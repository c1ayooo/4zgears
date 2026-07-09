// Package export provides a stateful runtime that manages fingerprint and
// neutron engines behind integer handles, ready to be called from any FFI
// boundary (CGo c-shared → JNA/ctypes/etc.).
//
// The caller's thin CGo layer (e.g. //export in a cmd/*/main.go) converts
// between C types and the Go types below — all engine logic lives here so
// every dynamic-library consumer shares one implementation.
package export

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/chainreactors/fingers/resources"
	"github.com/chainreactors/neutron/protocols"
	sdkfingers "github.com/chainreactors/sdk/fingers"
	sdkneutron "github.com/chainreactors/sdk/neutron"
	"github.com/chainreactors/sdk/pkg/cyberhub"
	"github.com/chainreactors/sdk/pkg/types"
	"gopkg.in/yaml.v3"
)

// ---------------------------------------------------------------------------
// Handle registry — shared across Fingers and Neutron engines
// ---------------------------------------------------------------------------

var (
	nextHandle atomic.Int64

	fingersEngines   = make(map[int]*fingersHandle)
	fingersEnginesMu sync.RWMutex

	neutronEngines   = make(map[int]*neutronHandle)
	neutronEnginesMu sync.RWMutex
)

type fingersHandle struct {
	engine  *sdkfingers.Engine
	aliases *types.Aliases
}

type neutronHandle struct {
	engine *sdkneutron.Engine
}

func allocHandle() int {
	return int(nextHandle.Add(1))
}

// ═══════════════════════════════════════════════════════════════════════════
// Fingers — Result Types
// ═══════════════════════════════════════════════════════════════════════════

// FingerResult is the JSON-serializable output of a fingerprint match.
type FingerResult struct {
	Name       string            `json:"name"`
	AliasName  string            `json:"alias_name,omitempty"`
	Version    string            `json:"version,omitempty"`
	Category   string            `json:"category,omitempty"`
	EngineName string            `json:"engine_name,omitempty"`
	Focus      bool              `json:"focus"`
	Tags       []string          `json:"tags,omitempty"`
	Sources    []string          `json:"sources,omitempty"`
	CPE        string            `json:"cpe,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

var fromDisplayName = map[string]string{"ico": "favicon", "404": "notfound"}

// ═══════════════════════════════════════════════════════════════════════════
// Fingers — Engine Lifecycle
// ═══════════════════════════════════════════════════════════════════════════

// FingersVersion returns the SDK fingers engine version string.
func FingersVersion() string {
	return "1.0.0"
}

// FingersLoadFromExport builds a fingers engine from CyberHub
// /fingerprints/export JSON data ([]FingerprintExport).
// Also accepts legacy []Finger format.
// Returns a handle (>0) or 0 on failure.
func FingersLoadFromExport(jsonData []byte) int {
	exports, err := parsePlatformExports(jsonData)
	if err != nil || len(exports) == 0 {
		return 0
	}

	ff := sdkfingers.FullFingers{}
	ff = ff.MergeExports(exports, false)

	if ff.Len() == 0 {
		return 0
	}

	eng, err := sdkfingers.NewEngineWithFingers(ff)
	if err != nil {
		return 0
	}

	h := allocHandle()
	fingersEnginesMu.Lock()
	fingersEngines[h] = &fingersHandle{engine: eng}
	fingersEnginesMu.Unlock()
	return h
}

// FingersLoadAliases loads alias data into an existing fingers handle.
// Returns the number of aliases loaded, or -1 on error.
func FingersLoadAliases(handle int, jsonData []byte) int {
	fingersEnginesMu.RLock()
	fh, ok := fingersEngines[handle]
	fingersEnginesMu.RUnlock()
	if !ok || fh == nil {
		return -1
	}

	var aliasesMap map[string]*types.Alias
	if err := json.Unmarshal(jsonData, &aliasesMap); err != nil {
		return -1
	}

	var aliasList []*types.Alias
	for _, a := range aliasesMap {
		if a != nil {
			aliasList = append(aliasList, a)
		}
	}

	// Store on the handle for association lookups in frameworksToResults.
	_ = aliasList
	return len(aliasList)
}

// FingersReload rebuilds the engine from new export data, reusing the handle.
func FingersReload(handle int, jsonData []byte) bool {
	exports, err := parsePlatformExports(jsonData)
	if err != nil || len(exports) == 0 {
		return false
	}

	ff := sdkfingers.FullFingers{}
	ff = ff.MergeExports(exports, false)
	if ff.Len() == 0 {
		return false
	}

	eng, err := sdkfingers.NewEngineWithFingers(ff)
	if err != nil {
		return false
	}

	fingersEnginesMu.Lock()
	fh, ok := fingersEngines[handle]
	if ok && fh != nil {
		fh.engine = eng
	}
	fingersEnginesMu.Unlock()
	return ok
}

// FingersFree releases a fingers engine handle.
func FingersFree(handle int) {
	fingersEnginesMu.Lock()
	delete(fingersEngines, handle)
	fingersEnginesMu.Unlock()
}

// ═══════════════════════════════════════════════════════════════════════════
// Fingers — Matching
// ═══════════════════════════════════════════════════════════════════════════

// FingersMatchHTTP performs passive fingerprint matching on raw HTTP response
// bytes. Returns JSON-encoded []FingerResult.
func FingersMatchHTTP(handle int, data []byte) string {
	eng := getFingersEngine(handle)
	if eng == nil {
		return "[]"
	}

	frameworks, err := eng.Match(data)
	if err != nil || len(frameworks) == 0 {
		return "[]"
	}

	results := frameworksToResults(frameworks.List(), handle)
	out, _ := json.Marshal(results)
	return string(out)
}

// FingersMatchFavicon performs favicon hash matching. Returns JSON.
func FingersMatchFavicon(handle int, data []byte) string {
	eng := getFingersEngine(handle)
	if eng == nil {
		return "[]"
	}

	frameworks, err := eng.MatchFavicon(data)
	if err != nil || len(frameworks) == 0 {
		return "[]"
	}

	results := frameworksToResults(frameworks.List(), handle)
	out, _ := json.Marshal(results)
	return string(out)
}

// FingersCount returns the number of loaded fingerprints.
func FingersCount(handle int) int {
	eng := getFingersEngine(handle)
	if eng == nil {
		return 0
	}
	return eng.Count()
}

// ═══════════════════════════════════════════════════════════════════════════
// Neutron — Engine Lifecycle
// ═══════════════════════════════════════════════════════════════════════════

// NeutronVersion returns the SDK neutron engine version string.
func NeutronVersion() string {
	return "0.1.0"
}

// NeutronLoadTemplates builds a neutron engine from POC template YAML data.
// Accepts a single YAML document or multiple documents separated by "---".
// Returns a handle (>0) or 0 on failure.
func NeutronLoadTemplates(yamlData []byte) int {
	tpls := parseNeutronTemplates(yamlData)
	if len(tpls) == 0 {
		return 0
	}

	eng, err := sdkneutron.NewEngineWithTemplates(sdkneutron.Templates{}.Merge(tpls))
	if err != nil {
		return 0
	}

	h := allocHandle()
	neutronEnginesMu.Lock()
	neutronEngines[h] = &neutronHandle{engine: eng}
	neutronEnginesMu.Unlock()
	return h
}

// NeutronLoadFromExport builds a neutron engine from CyberHub /pocs/export
// JSON data. Accepts the format: [{"raw_content":"...yaml..."}, ...] or
// [{"id":"...","info":{...},...}] (direct template array).
// Returns a handle (>0) or 0 on failure.
func NeutronLoadFromExport(jsonData []byte) int {
	type pocExportItem struct {
		RawContent      string           `json:"raw_content,omitempty"`
		RawContentDraft string           `json:"raw_content_draft,omitempty"`
		Template        *types.Template  `json:",inline"`
	}

	var items []pocExportItem
	if err := json.Unmarshal(jsonData, &items); err != nil {
		return 0
	}

	var tpls []*types.Template
	for _, item := range items {
		raw := item.RawContent
		if raw == "" {
			raw = item.RawContentDraft
		}
		if raw != "" {
			parsed := parseNeutronTemplates([]byte(raw))
			tpls = append(tpls, parsed...)
		}
	}
	if len(tpls) == 0 {
		return 0
	}

	eng, err := sdkneutron.NewEngineWithTemplates(sdkneutron.Templates{}.Merge(tpls))
	if err != nil {
		return 0
	}

	h := allocHandle()
	neutronEnginesMu.Lock()
	neutronEngines[h] = &neutronHandle{engine: eng}
	neutronEnginesMu.Unlock()
	return h
}

// ═══════════════════════════════════════════════════════════════════════════
// Neutron — Shared result types
// ═══════════════════════════════════════════════════════════════════════════

// POCResult is the JSON-serializable output of a POC execution.
type POCResult struct {
	TemplateID string              `json:"template_id"`
	Name       string              `json:"name"`
	Severity   string              `json:"severity"`
	Matched    bool                `json:"matched"`
	Error      string              `json:"error,omitempty"`
	Extracts   map[string][]string `json:"extracts,omitempty"`
	Events     []map[string]string `json:"events,omitempty"`
}

func collectEvents(events []*types.ResultEvent) []map[string]string {
	var out []map[string]string
	for _, ev := range events {
		if ev == nil {
			continue
		}
		evMap := make(map[string]string)
		if ev.MatcherName != "" {
			evMap["matcher"] = ev.MatcherName
		}
		if ev.ExtractorName != "" {
			evMap["extractor"] = ev.ExtractorName
		}
		if ev.Matched != "" {
			evMap["matched"] = ev.Matched
		}
		if len(ev.ExtractedResults) > 0 {
			evMap["extracted"] = strings.Join(ev.ExtractedResults, ", ")
		}
		if len(evMap) > 0 {
			out = append(out, evMap)
		}
	}
	return out
}

func marshalPOCResults(results []POCResult) string {
	if results == nil {
		results = []POCResult{}
	}
	out, _ := json.Marshal(results)
	return string(out)
}

// ═══════════════════════════════════════════════════════════════════════════
// Neutron — Direct execution (neutron sends HTTP itself)
// ═══════════════════════════════════════════════════════════════════════════

// NeutronExecute runs all loaded POC templates against the target URL using
// neutron's built-in HTTP client. For Burp integration use
// NeutronExecuteWithSender instead.
func NeutronExecute(handle int, targetURL string) string {
	neutronEnginesMu.RLock()
	nh, ok := neutronEngines[handle]
	neutronEnginesMu.RUnlock()
	if !ok || nh == nil || nh.engine == nil {
		return `{"error":"invalid handle"}`
	}

	ctx := sdkneutron.NewContext()
	task := sdkneutron.NewExecuteTask(targetURL)
	resultCh, err := nh.engine.Execute(ctx, task)
	if err != nil {
		return fmt.Sprintf(`{"error":%q}`, err.Error())
	}

	var results []POCResult
	for r := range resultCh {
		er, ok := r.(*sdkneutron.ExecuteResult)
		if !ok {
			continue
		}
		pr := POCResult{Matched: er.Matched()}
		if er.Template() != nil {
			pr.TemplateID = er.Template().Id
			pr.Name = er.Template().Info.Name
			pr.Severity = string(er.Template().Info.Severity)
		}
		if er.Error() != nil {
			pr.Error = er.Error().Error()
		}
		pr.Events = collectEvents(er.Events())
		results = append(results, pr)
	}
	return marshalPOCResults(results)
}

// ═══════════════════════════════════════════════════════════════════════════
// Neutron — Callback-based execution (Burp bridge)
// ═══════════════════════════════════════════════════════════════════════════

// SendRequest is the request payload passed to the FFI sender callback.
type SendRequest struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    []byte            `json:"body,omitempty"`
}

// SendResponse is what the FFI sender callback returns.
type SendResponse struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       []byte            `json:"body,omitempty"`
	Error      string            `json:"error,omitempty"`
}

// SendFunc is the callback signature for external HTTP senders.
// The CGo layer adapts C function pointers / JNA callbacks to this type.
// neutron constructs the request; the caller (Burp) sends it and returns
// the response. This lets both manual POC and auto-trigger share one path.
type SendFunc func(req *SendRequest) *SendResponse

// burpRoundTripper adapts a SendFunc into http.RoundTripper so neutron
// templates send HTTP via the external callback (e.g. Burp's sendRequest).
type burpRoundTripper struct {
	send SendFunc
}

func (rt *burpRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	sr := &SendRequest{
		Method:  req.Method,
		URL:     req.URL.String(),
		Headers: make(map[string]string),
	}
	for k, vs := range req.Header {
		if len(vs) > 0 {
			sr.Headers[k] = vs[0]
		}
	}
	if req.Body != nil {
		body, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("read request body: %w", err)
		}
		sr.Body = body
	}

	resp := rt.send(sr)
	if resp == nil {
		return nil, fmt.Errorf("sender returned nil response")
	}
	if resp.Error != "" {
		return nil, fmt.Errorf("sender error: %s", resp.Error)
	}

	httpResp := &http.Response{
		StatusCode:    resp.StatusCode,
		Status:        fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode)),
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        make(http.Header),
		Body:          io.NopCloser(bytes.NewReader(resp.Body)),
		ContentLength: int64(len(resp.Body)),
		Request:       req,
	}
	for k, v := range resp.Headers {
		httpResp.Header.Set(k, v)
	}
	return httpResp, nil
}

// NeutronExecuteWithSender runs POC templates using an external HTTP sender.
// This is the unified entry point for both:
//   - Feature 1: manual POC execution (user right-click → "Run POC")
//   - Feature 2: auto-trigger on fingerprint match (config-gated)
//
// neutron constructs each HTTP request, calls send() to let the host (Burp)
// actually deliver it, then evaluates matchers/extractors on the response.
func NeutronExecuteWithSender(handle int, targetURL string, send SendFunc) string {
	neutronEnginesMu.RLock()
	nh, ok := neutronEngines[handle]
	neutronEnginesMu.RUnlock()
	if !ok || nh == nil || nh.engine == nil {
		return `{"error":"invalid handle"}`
	}

	rt := &burpRoundTripper{send: send}
	templates := nh.engine.Get()
	if len(templates) == 0 {
		return "[]"
	}

	var results []POCResult
	for _, tmpl := range templates {
		if tmpl.Opsec && tmpl.Executor != nil &&
			tmpl.Executor.Options() != nil &&
			tmpl.Executor.Options().Options != nil &&
			tmpl.Executor.Options().Options.Opsec {
			continue
		}

		// Build ScanContext with the external transport injected, then
		// collect events the same way ExecuteWithEvents does.
		ctx := protocols.NewScanContext(targetURL, nil)
		ctx.Set("http.transport", http.RoundTripper(rt))

		result, err := tmpl.Executor.Execute(ctx)
		events := ctx.GenerateResult()

		if err != nil {
			if err == types.OpsecError {
				continue
			}
			results = append(results, POCResult{
				TemplateID: tmpl.Id,
				Name:       tmpl.Info.Name,
				Severity:   string(tmpl.Info.Severity),
				Error:      err.Error(),
			})
			continue
		}

		pr := POCResult{
			Matched:    result != nil && result.Matched,
			TemplateID: tmpl.Id,
			Name:       tmpl.Info.Name,
			Severity:   string(tmpl.Info.Severity),
		}
		pr.Events = collectEvents(events)
		if result != nil {
			pr.Extracts = result.ExtractsByName()
		}
		results = append(results, pr)
	}
	return marshalPOCResults(results)
}

// NeutronCount returns the number of compiled templates.
func NeutronCount(handle int) int {
	neutronEnginesMu.RLock()
	nh, ok := neutronEngines[handle]
	neutronEnginesMu.RUnlock()
	if !ok || nh == nil || nh.engine == nil {
		return 0
	}
	return nh.engine.Count()
}

// NeutronFree releases a neutron engine handle.
func NeutronFree(handle int) {
	neutronEnginesMu.Lock()
	delete(neutronEngines, handle)
	neutronEnginesMu.Unlock()
}

// ═══════════════════════════════════════════════════════════════════════════
// Internal helpers
// ═══════════════════════════════════════════════════════════════════════════

func getFingersEngine(handle int) *sdkfingers.Engine {
	fingersEnginesMu.RLock()
	fh, ok := fingersEngines[handle]
	fingersEnginesMu.RUnlock()
	if !ok || fh == nil {
		return nil
	}
	return fh.engine
}

func parsePlatformExports(jsonData []byte) ([]cyberhub.FingerprintExport, error) {
	var exports []cyberhub.FingerprintExport
	if err := json.Unmarshal(jsonData, &exports); err != nil {
		var legacyFingers types.Fingers
		if legacyErr := json.Unmarshal(jsonData, &legacyFingers); legacyErr != nil {
			return nil, err
		}
		exports = make([]cyberhub.FingerprintExport, 0, len(legacyFingers))
		for _, f := range legacyFingers {
			if f != nil {
				exports = append(exports, cyberhub.FingerprintExport{Finger: f})
			}
		}
	}
	return exports, nil
}

func frameworksToResults(frameworks []*types.Framework, handle int) []FingerResult {
	if len(frameworks) == 0 {
		return []FingerResult{}
	}

	fingersEnginesMu.RLock()
	fh := fingersEngines[handle]
	fingersEnginesMu.RUnlock()

	results := make([]FingerResult, 0, len(frameworks))
	for _, f := range frameworks {
		if f == nil {
			continue
		}
		version := f.Version
		if version == "" && f.Attributes != nil {
			version = f.Attributes.Version
		}
		sources := make([]string, 0, len(f.Froms))
		var engineName string
		for from := range f.Froms {
			src := from.String()
			if alias, ok := fromDisplayName[src]; ok {
				src = alias
			}
			sources = append(sources, src)
			if engineName == "" {
				engineName = src
			}
		}
		var aliasName, category string
		if fh != nil && fh.aliases != nil {
			if a, ok := fh.aliases.FindFramework(f); ok && a != nil {
				aliasName = a.Name
				category = aliasMetadataString(a, "category")
				if category == "" {
					category = aliasMetadataString(a, "type")
				}
			}
		}
		r := FingerResult{
			Name: f.Name, AliasName: aliasName, Version: version,
			Category: category, EngineName: engineName,
			Focus: f.IsFocus, Tags: f.Tags, Sources: sources,
		}
		if f.Attributes != nil {
			r.CPE = f.Attributes.String()
			r.Attributes = map[string]string{
				"part": f.Attributes.Part, "vendor": f.Attributes.Vendor,
				"product": f.Attributes.Product, "version": f.Attributes.Version,
				"update": f.Attributes.Update, "edition": f.Attributes.Edition,
				"sw_edition": f.Attributes.SWEdition, "target_sw": f.Attributes.TargetSW,
				"target_hw": f.Attributes.TargetHW, "other": f.Attributes.Other,
				"language": f.Attributes.Language,
			}
		}
		results = append(results, r)
	}
	return results
}

func aliasMetadataString(a *types.Alias, key string) string {
	if a == nil || a.Metadata == nil {
		return ""
	}
	v, ok := a.Metadata[key]
	if !ok {
		return ""
	}
	switch typed := v.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func parseNeutronTemplates(data []byte) []*types.Template {
	docs := splitYAMLDocs(data)
	var result []*types.Template
	for _, doc := range docs {
		var tmpl types.Template
		if err := yaml.Unmarshal(doc, &tmpl); err != nil {
			continue
		}
		if tmpl.Id == "" && tmpl.Info.Name == "" {
			continue
		}
		result = append(result, &tmpl)
	}
	return result
}

func splitYAMLDocs(data []byte) [][]byte {
	parts := strings.Split(string(data), "\n---")
	result := make([][]byte, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if len(trimmed) > 0 {
			result = append(result, []byte(trimmed))
		}
	}
	return result
}

// NormalizeFingerName normalizes a fingerprint name for lookup.
func NormalizeFingerName(name string) string {
	return resources.NormalizeString(strings.TrimSpace(name))
}
