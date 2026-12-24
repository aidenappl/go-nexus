package nexus

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// APL-1183: cloud_agents decodes with a true default (older Nexus, non-task kinds) and is sent
// only when set.

func TestCloudAgentsDecodes(t *testing.T) {
	cases := []struct {
		name string
		json string
		want bool
	}{
		{"absent (older Nexus)", `{"handle":"APL-1","kind":"task"}`, true},
		{"true", `{"handle":"APL-1","kind":"task","cloud_agents":true}`, true},
		{"false", `{"handle":"APL-1","kind":"task","cloud_agents":false}`, false},
	}
	for _, c := range cases {
		var a Article
		if err := json.Unmarshal([]byte(c.json), &a); err != nil || a.CloudAgents != c.want || a.Handle != "APL-1" {
			t.Errorf("Article %s: %+v, %v", c.name, a, err)
		}
		var h Head
		if err := json.Unmarshal([]byte(c.json), &h); err != nil || h.CloudAgents != c.want || h.Handle != "APL-1" {
			t.Errorf("Head %s: %+v, %v", c.name, h, err)
		}
	}
}

// ThreadState embeds Article: its own fields must survive Article's UnmarshalJSON.
func TestThreadStateKeepsItsFields(t *testing.T) {
	for _, c := range []struct {
		json string
		want bool
	}{
		{`{"handle":"APL-7","rev":3,"ready":true,"replies":2,"links":[{"kind":"blocks","handle":"APL-8"}],"lease":{"agent":"a","active":true}}`, true},
		{`{"handle":"APL-7","rev":3,"ready":true,"replies":2,"links":[{"kind":"blocks","handle":"APL-8"}],"lease":{"agent":"a","active":true},"cloud_agents":false}`, false},
	} {
		var ts ThreadState
		if err := json.Unmarshal([]byte(c.json), &ts); err != nil {
			t.Fatal(err)
		}
		if ts.Handle != "APL-7" || *ts.Rev != 3 || !ts.Ready || ts.Replies != 2 || len(ts.Links) != 1 || ts.Lease == nil || !ts.Lease.Active || ts.CloudAgents != c.want {
			t.Errorf("thread state = %+v", ts)
		}
	}
	// Through Thread (GET /v1/threads/{id}) and Brief heads too.
	var th Thread
	if err := json.Unmarshal([]byte(`{"thread":{"handle":"APL-7","ready":true,"cloud_agents":false},"followups":[{"handle":"APL-7"}]}`), &th); err != nil {
		t.Fatal(err)
	}
	if th.Thread.CloudAgents || !th.Thread.Ready || len(th.Followups) != 1 || !th.Followups[0].CloudAgents {
		t.Errorf("thread = %+v", th)
	}
	var b Brief
	if err := json.Unmarshal([]byte(`{"ready":[{"handle":"APL-1"},{"handle":"APL-2","cloud_agents":false}]}`), &b); err != nil {
		t.Fatal(err)
	}
	if !b.Ready[0].CloudAgents || b.Ready[1].CloudAgents {
		t.Errorf("brief = %+v", b.Ready)
	}
}

func TestCloudAgentsEncodesOnlyWhenSet(t *testing.T) {
	off := false
	for _, c := range []struct {
		name string
		v    any
		want string // "" = must be absent
	}{
		{"NewTask nil", NewTask{Namespace: "appleby", Subject: "s"}, ""},
		{"NewTask false", NewTask{Namespace: "appleby", Subject: "s", CloudAgents: &off}, `"cloud_agents":false`},
		{"Revise nil", Revise{BaseRev: 2}, ""},
		{"Revise false", Revise{BaseRev: 2, CloudAgents: &off}, `"cloud_agents":false`},
	} {
		b, err := json.Marshal(c.v)
		if err != nil {
			t.Fatal(err)
		}
		got := string(b)
		if c.want == "" && strings.Contains(got, "cloud_agents") {
			t.Errorf("%s: sent cloud_agents: %s", c.name, got)
		}
		if c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

// End to end through the client: the request carries it, the response decodes it.
func TestCloudAgentsThroughClient(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		switch r.URL.Path {
		case "/v1/tasks":
			_, _ = io.WriteString(w, `{"success":true,"data":{"handle":"APL-2","rev":1,"cloud_agents":false}}`)
		case "/v1/threads/APL-2/revisions":
			_, _ = io.WriteString(w, `{"success":true,"data":{"handle":"APL-2","rev":2}}`)
		}
	}))
	defer srv.Close()
	c := New("nxa_t", WithURL(srv.URL))
	off := false
	a, _, err := c.CreateTask(context.Background(), NewTask{Namespace: "appleby", Subject: "s", Body: "b", Priority: "p2", CloudAgents: &off})
	if err != nil || a.CloudAgents {
		t.Fatalf("create = %+v, %v", a, err)
	}
	a, _, err = c.ReviseThread(context.Background(), "APL-2", Revise{BaseRev: 1, Priority: ptr("p1")})
	if err != nil || !a.CloudAgents {
		t.Fatalf("revise from an older Nexus = %+v, %v", a, err)
	}
	if !strings.Contains(bodies[0], `"cloud_agents":false`) || strings.Contains(bodies[1], "cloud_agents") {
		t.Errorf("bodies = %q", bodies)
	}
}

func ptr[T any](v T) *T { return &v }
