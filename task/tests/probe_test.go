package probe

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type runResponse struct {
	Code      int             `json:"code"`
	Result    json.RawMessage `json:"result"`
	Error     string          `json:"error"`
	Duplicate bool            `json:"duplicate"`
}

func startEngine(t *testing.T) {
	t.Helper()
	repo := "/app/risk_engine"
	bin := filepath.Join(t.TempDir(), "risk_engine")
	build := exec.Command("go", "build", "-mod=vendor", "-o", bin, "./cmd/risk_engine")
	build.Dir = repo
	build.Env = append(os.Environ(), "GOCACHE=/tmp/gocache")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	logFile, err := os.Create(filepath.Join(t.TempDir(), "engine.log"))
	if err != nil {
		t.Fatalf("create log: %v", err)
	}
	cmd := exec.Command(bin, "-c", "cmd/risk_engine/config.yaml")
	cmd.Dir = repo
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		t.Fatalf("start engine: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = logFile.Close()
	})

	deadline := time.Now().Add(25 * time.Second)
	for {
		resp, err := http.Get("http://127.0.0.1:8889/engine/list")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("engine did not become ready: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func postRun(t *testing.T, body string) runResponse {
	t.Helper()
	resp, err := http.Post("http://127.0.0.1:8889/engine/run", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("POST /engine/run: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read run response: %v", err)
	}
	var out runResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode run response %q: %v", raw, err)
	}
	return out
}

func getMetrics(t *testing.T) string {
	t.Helper()
	resp, err := http.Get("http://127.0.0.1:8889/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read metrics: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status %d, body %q", resp.StatusCode, raw)
	}
	return string(raw)
}

type seriesKey struct {
	flow   string
	action string
}

func parseSeries(t *testing.T, metrics string) map[seriesKey]int {
	t.Helper()
	out := map[seriesKey]int{}
	for _, line := range strings.Split(metrics, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.HasPrefix(line, "risk_engine_requests_total{") {
			t.Fatalf("unexpected metric line: %q", line)
		}
		end := strings.LastIndex(line, "}")
		if end < 0 {
			t.Fatalf("malformed metric line: %q", line)
		}
		labels := line[len("risk_engine_requests_total{"):end]
		rest := strings.Fields(line[end+1:])
		if len(rest) != 1 {
			t.Fatalf("malformed metric value: %q", line)
		}
		var key seriesKey
		for _, pair := range strings.Split(labels, ",") {
			kv := strings.SplitN(pair, "=", 2)
			if len(kv) != 2 {
				t.Fatalf("malformed label %q in %q", pair, line)
			}
			value := strings.Trim(kv[1], `"`)
			switch kv[0] {
			case "flow":
				key.flow = value
			case "action":
				key.action = value
			default:
				t.Fatalf("unexpected label %q in %q", kv[0], line)
			}
		}
		var count int
		if _, err := fmt.Sscanf(rest[0], "%d", &count); err != nil {
			t.Fatalf("bad metric value %q: %v", rest[0], err)
		}
		out[key] = count
	}
	return out
}

func TestExactOnceMetrics(t *testing.T) {
	startEngine(t)

	req1 := `{"key":"flow_ruleset","version":"1.0","req_id":"probe-1","uid":1001,"features":{"feature_1":55,"feature_2":true,"feature_3":"a"}}`
	req2 := `{"key":"flow_ruleset","version":"1.0","req_id":"probe-2","uid":1002,"features":{"feature_1":10,"feature_2":true,"feature_3":"z"}}`
	req3 := `{"key":"flow_tree","version":"1.0","req_id":"probe-3","uid":1003,"features":{"feature_num":-55,"feature_bool":false}}`

	first := postRun(t, req1)
	if first.Code != 200 {
		t.Fatalf("first run code=%d error=%q", first.Code, first.Error)
	}
	second := postRun(t, req2)
	if second.Code != 200 {
		t.Fatalf("second run code=%d error=%q", second.Code, second.Error)
	}
	third := postRun(t, req3)
	if third.Code != 200 {
		t.Fatalf("third run code=%d error=%q", third.Code, third.Error)
	}
	duplicate := postRun(t, req1)
	if duplicate.Code != first.Code {
		t.Fatalf("duplicate code=%d want %d", duplicate.Code, first.Code)
	}
	if string(duplicate.Result) != string(first.Result) {
		t.Fatalf("duplicate result changed:\nfirst: %s\ndup:   %s", first.Result, duplicate.Result)
	}

	metrics := getMetrics(t)
	if strings.Contains(metrics, "probe-1") || strings.Contains(metrics, "1001") {
		t.Fatalf("metrics leaked request identity:\n%s", metrics)
	}
	series := parseSeries(t, metrics)
	total := 0
	for _, count := range series {
		total += count
	}
	if total != 3 {
		t.Fatalf("total counted=%d want 3 (series=%v)\n%s", total, series, metrics)
	}
	reject := series[seriesKey{flow: "flow_ruleset", action: "reject"}]
	if reject != 1 {
		t.Fatalf("flow_ruleset reject count=%d want 1 (series=%v)\n%s", reject, series, metrics)
	}
	if len(series) < 2 {
		t.Fatalf("expected at least two series, got %v", series)
	}
}
