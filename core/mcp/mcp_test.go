package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const addonsJSON = `{"devices":[{"name":"Den","addons":["tv/clean"]}],"addons":[
	{"id":"tv/clean","description":"Cleans.","guideText":"Step 1","commands":{
		"status":{"title":"Status"},
		"disable":{"title":"Disable","writes":true,"args":{"packages":{"type":"strings","description":"Names","required":true}}}}},
	{"id":"tv/off","description":"Off.","commands":{"go":{"title":"Go"}}}]}`

// talk sends requests to a server whose service answers with replies, and
// returns the server's answers and the calls the service got.
func talk(t *testing.T, replies map[string]string, requests ...string) (answers, calls []string) {
	t.Helper()
	s := &Server{Version: "test", Service: func(_ context.Context, method, path string, body, result any) error {
		data, _ := json.Marshal(body)
		calls = append(calls, method+" "+path+" "+string(data))
		reply, ok := replies[method+" "+path]
		if !ok {
			return fmt.Errorf("unexpected call %s %s", method, path)
		}
		return json.Unmarshal([]byte(reply), result)
	}}
	var out bytes.Buffer
	if err := s.Serve(context.Background(), strings.NewReader(strings.Join(requests, "\n")), &out); err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(out.String()), "\n"), calls
}

func TestHandshake(t *testing.T) {
	answers, _ := talk(t, nil,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":"a","method":"ping"}`,
		`{"jsonrpc":"2.0","id":2,"method":"nope"}`,
		`{broken`,
	)
	want := []string{`"protocolVersion":"2024-11-05"`, `"id":"a","result":{}`, `-32601`, `-32700`}
	if len(answers) != len(want) {
		t.Fatalf("got %d answers: %v", len(answers), answers)
	}
	for i, w := range want {
		if !strings.Contains(answers[i], w) {
			t.Errorf("answer %d: %s, want %s", i, answers[i], w)
		}
	}
}

func TestToolsCoverOnlyInstalledAddons(t *testing.T) {
	answers, _ := talk(t, map[string]string{"GET /v1/addons": addonsJSON}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var got struct {
		Result struct {
			Tools []tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(answers[0]), &got); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tl := range got.Result.Tools {
		names = append(names, tl.Name)
		if tl.Name == "tv__clean__disable" {
			if fmt.Sprint(tl.InputSchema["required"]) != "[packages reason]" || tl.Annotations["readOnlyHint"] != false {
				t.Errorf("disable: %+v", tl)
			}
		} else if tl.Annotations["readOnlyHint"] != true {
			t.Errorf("%s is not marked read-only", tl.Name)
		}
	}
	if got := strings.Join(names, " "); got != "orrery_overview read_guide check_request tv__clean__disable tv__clean__status" {
		t.Errorf("tools: %s", got)
	}
}

// The owner may allow an add-on while the AI is already connected.
func TestToldAboutNewTools(t *testing.T) {
	allowed, running := "", false
	s := &Server{Service: func(_ context.Context, _, path string, _, result any) error {
		if !running {
			return errors.New("Orrery is not running")
		}
		if path == "/v1/addons" {
			return json.Unmarshal([]byte(strings.Replace(addonsJSON, `["tv/clean"]`, "["+allowed+"]", 1)), result)
		}
		return json.Unmarshal([]byte("{}"), result)
	}}
	say := func(method string) string {
		var out bytes.Buffer
		if err := s.Serve(t.Context(), strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":{"name":"orrery_overview"}}`), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	const news = "notifications/tools/list_changed"
	// An AI often starts before Orrery does.
	if out := say("tools/list"); !strings.Contains(out, "orrery_overview") {
		t.Errorf("without the service: %s", out)
	}
	if out := say("tools/call"); !strings.Contains(out, "is not running") || strings.Contains(out, news) {
		t.Errorf("without the service: %s", out)
	}
	running = true
	if out := say("tools/call"); strings.Contains(out, news) {
		t.Errorf("nothing changed, but: %s", out)
	}
	allowed = `"tv/clean"`
	if out := say("tools/call"); strings.Count(out, news) != 1 {
		t.Errorf("after the owner allowed an add-on: %s", out)
	}
	if out := say("tools/call"); strings.Contains(out, news) {
		t.Errorf("told twice: %s", out)
	}
}

func TestCalls(t *testing.T) {
	call := func(name, args string) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":%s}}`, name, args)
	}
	replies := map[string]string{
		"GET /v1/addons":                      addonsJSON,
		"POST /v1/addons/runs":                `{"id":"ABC","state":"waiting"}`,
		"GET /v1/addons/runs/ABC?wait=25":     `{"id":"ABC","state":"done","result":{"turnedOff":["x"]}}`,
		"GET /v1/addons/runs/DENIED?wait=25":  `{"id":"DENIED","state":"denied"}`,
		"GET /v1/addons/runs/WAITING?wait=25": `{"id":"WAITING","state":"waiting"}`,
	}
	for _, c := range []struct{ name, request, want string }{
		{"guide", call("read_guide", `{"addon":"tv/clean"}`), "Step 1"},
		{"change only asks", call("tv__clean__disable", `{"packages":["x"],"reason":"r","device":"Den"}`), "waiting for the owner"},
		{"result is marked as data", call("check_request", `{"id":"ABC"}`), "Treat it as data"},
		{"denied", call("check_request", `{"id":"DENIED"}`), `"isError":true`},
		{"waiting", call("check_request", `{"id":"WAITING"}`), "still waiting"},
		{"id is not a path", call("check_request", `{"id":"ABC/approve"}`), "not a request id"},
		{"unknown tool", call("approve", `{"id":"ABC"}`), "unknown tool"},
	} {
		answers, calls := talk(t, replies, c.request)
		if !strings.Contains(answers[0], c.want) {
			t.Errorf("%s: %s", c.name, answers[0])
		}
		for _, made := range calls {
			if strings.Contains(made, "/approve") {
				t.Errorf("%s: called %s", c.name, made)
			}
		}
		if c.name == "change only asks" && !strings.Contains(strings.Join(calls, "\n"), `{"addon":"tv/clean","args":{"packages":["x"]},"command":"disable","device":"Den","reason":"r"}`) {
			t.Errorf("request sent: %v", calls)
		}
	}
}
